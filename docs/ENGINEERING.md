# ENGINEERING DOC
Calculated distance between Point A and Point B using Haversine formula instead of Pythagoras Theorem.
- This is because Haversine formula calculates the distance between two points on a curved surface
- As opposed to Pythagoras Theorem's flat plane.

## Problem
Finding the distance between a rider and a driver

## Why Pythagoras fails in this scenario?
Degrees aren't a fixed distance: one degree of longitude shrinks as you move away from the equator. Plugging raw lat/lng into Pythagoras mixes up units.

## Alternatives considered:
A flat approximation (simple scaling) is fast and quite accurate for short trips near the equator, like in Klang Valley. Vincenty's formula is more precise because it treats Earth as slightly squashed rather than a perfect sphere.

| Formula | Rejected? | Why? |
|---------|-----------|------|
| Pythagoras (raw lat/lng) | Yes | Treats a degree as a fixed distance, but one degree of longitude shrinks away from the equator. The answer also comes out in degrees, not km. |
| Flat approximation (equirectangular) | Yes, for now | Fast, and accurate for short trips near the equator, but the error grows with distance and latitude. Not measured against Haversine yet, so it stays a possible optimisation. |
| Haversine | No (chosen) | Correct for any two points on a sphere, short to implement, and needs only the standard `math` package. Costs several trig calls per driver. |
| Vincenty | Yes | More precise because it models Earth as an ellipsoid, but it is iterative, slower and more complex. That extra precision does not change which driver is nearest. |

## Evidence
| Test | Formula | From (lat, lng) | To (lat, lng) | Result |
|------|---------|-----------------|---------------|--------|
| KLCC → Sunway Pyramid | Haversine (`haversine`) | (3.1579, 101.7116) | (3.0731, 101.6070) | 14.96 km (matches hand calculation) |

## Trade-off and consequences:
Haversine costs several trig operations per driver. It's fine for 3 drivers, but may lag off at ~100,000 drivers. (Untested)
### Future suggestions:
- future grid or index decision.

# Matching: linear search (baseline)
`linearSearch(pickupLocation, drivers)` finds the nearest available driver to a passenger's pickup point.

## How it works
- Loops through every driver once.
- Skips drivers that are not available.
- Calculates the Haversine distance to each available driver and keeps the smallest.
- Returns `*driver`. `nearestDriver` holds the memory address of the nearest driver found so far.
    - If a pointer wasn't used, setting `nearest.Available = false` would change only the copy. So the real driver stays available and can be matched twice.

| W/O pointer | With pointer |
|------------|-----|
| `nearest, found := linearSearch(p.Pickup, drivers)`| `nearest := linearSearch(p.Pickup, drivers)` |
|`var nearestDriver driver`, will create a copy |`var nearestDriver *driver`|
|`for _, d := range drivers...`, this creates another object, `d` |`for i := range drivers...`, drivers are accessed via index, `drivers[i]`. And `nearestDriver` holds the memory address of the drivers, `&drivers[i]`|



## Complexity
| Property | Complexity | Why |
|----------|------------|-----|
| Search time | O(n) | Every driver is checked once per search |
| Auxiliary space | O(1) | Only the current nearest driver and its distance are kept |

## Evidence
Passenger pickup at (3.0671, 101.6035), near Sunway University.

| Driver | Distance to pickup |
|--------|--------------------|
| driver-1 | 2.13 km |
| driver-2 | 0.77 km |
| driver-3 | 2.96 km |

| Scenario | Result |
|----------|--------|
| All drivers available | driver-2 |
| driver-2 marked unavailable through the returned pointer (`nearest.Available = false`), then search again | driver-1 |
| No drivers available | no match (`nil`) |
| Empty driver list | no match (`nil`) |

Pointer check: the first search compared 3 drivers and returned driver-2. After `nearest.Available = false`, the second search compared only 2 drivers (driver-1 and driver-3). The change reached the real driver in the slice, not a copy.

## Trade-off and consequences:
This is the baseline to compare against once spatial indexing is introduced. Every search checks every driver, so the cost grows with the number of drivers. (Not benchmarked yet)

### Risks of returning a pointer
| Risk | Why it happens | Status |
|------|----------------|--------|
| Stale pointer after `append` | The pointer refers to a slot in the slice's underlying array. If `append` outgrows that array, Go copies the drivers into a new one, and the old pointer then changes a driver nobody reads anymore. | Not hit yet: the driver list never grows after a search. |
| Anyone holding the pointer can change the driver | A pointer gives the caller full write access to the real driver, not just `Available`. | Accepted for now. |
| Find and reserve are two separate steps | Two searches can both return the same driver before either marks it unavailable. | Fixed: `matchPassenger` now does both inside one mutex lock (see below). |

# Concurrency: global mutex in `matchPassenger`

## Problem
When passengers are matched at the same time, two calls can both see the same driver as `Available`, both pick it, and both assign it. One driver ends up with two passengers (double-booking).

## How it works
- A package-level `var mu sync.Mutex` guards matching.
- `matchPassenger` starts with `mu.Lock()` and `defer mu.Unlock()`, so only one call runs the body at a time.
- Inside the lock it checks that the passenger is `Pending`, runs `linearSearch`, and marks the driver unavailable. The check and the reservation happen as one step, so no other call can take the driver in between.
- The status check is inside the lock too, so two calls for the same passenger cannot both see `Pending`.
- `defer` makes sure the lock is released on every return path, including the early `return nil`s.

## How the tests simulate concurrent matching
- Each `matchPassenger` call runs in its own goroutine, so the calls run at the same time instead of one after another. Called in a plain loop, each call finishes before the next starts and the race never happens.
- A `sync.WaitGroup` makes the test wait until every goroutine is done (`wg.Add(1)` before each goroutine, `defer wg.Done()` inside it, `wg.Wait()` before checking results).
- `matchPassenger` knows nothing about the WaitGroup; the test's goroutine wrapper calls `wg.Done()`.
- `go test -race` watches memory access while the goroutines run and reports any unsynchronised read and write of the same variable.

| Test | Setup | What it proves |
|------|-------|----------------|
| `TestConcurrentMatching` | 100 passengers, 5 drivers | No driver gets two passengers, and exactly 5 passengers are `Matched` |
| `TestConcurrentSamePassenger` | 1 passenger matched 100 times at once, 5 drivers | Exactly one call succeeds and only one driver is reserved |
| `TestConcurrentEnoughSupply` | 100 passengers, 100 drivers | Everyone is matched and no driver is double-booked |

## Evidence
From `go test -count=500 -run TestConcurrentMatching`, without `-race`:

| Version | Failing runs out of 500 | What failed |
|---------|-------------------------|-------------|
| No mutex (commit `cf58c63`) | 60 to 63 | Drivers with 2 passengers; 6 to 9 passengers matched against 5 drivers |
| Global mutex (commit `d27d141`) | 0 | Nothing |

With `-race`, the version without a mutex failed on every run: the write at `d.Available = false` raced with the read of `Available` in `linearSearch`. With the mutex, 100 runs of `go test -race` report no data race.

## Trade-off and consequences:
One lock for all matching is simple and correct, but only one passenger can be matched at a time, even when passengers are far apart and want different drivers. It is the baseline to compare finer-grained locking against.

# Benchmarking: `b.Loop()`

## How it works
- `for b.Loop() { ... }` runs the loop body as many times as Go needs for a stable average, then reports the time per run (`ns/op`).
- Code before the loop runs once and is not timed, so setup like `generateDrivers` does not skew the result.
- It replaces the older `for i := 0; i < b.N; i++` style (Go 1.24+). It also stops the compiler from optimising away a call whose result is unused.
- `BenchmarkMatchPassenger` resets the drivers from a backup and creates a fresh `Pending` passenger on every run, so each run does a real match. `b.StopTimer()` and `b.StartTimer()` keep that reset out of the timing.
- `BenchmarkMatchPassengerParallel` uses `b.RunParallel` instead, with one goroutine per CPU. The timer cannot be paused there, so the reset is included in its numbers.

Run with `go test -bench=. -run='^$' -benchmem -cpu=1,2,4,8`.

## Evidence
Global-mutex baseline on an Apple M5, 100 drivers, 10 runs each (raw output in `benchmarks/baseline-global-mutex.txt`):

| Benchmark | `-cpu=1` | `-cpu=2` | `-cpu=4` | `-cpu=8` |
|-----------|----------|----------|----------|----------|
| `BenchmarkMatchPassenger` | ~3.1 µs/op | ~3.8 µs/op | ~3.8 µs/op | ~3.8 µs/op |
| `BenchmarkMatchPassengerParallel` | ~3.0 µs/op | ~3.4 µs/op | ~3.8 µs/op | ~3.6 µs/op |

Both allocate 0 B per op.

## Trade-off and consequences:
In a parallel benchmark, `ns/op` is wall time divided by all operations, so it should drop as CPUs are added if matching scales. It stays flat at about 3 to 4 µs, because the global mutex lets only one goroutine match at a time. Extra CPUs add no throughput, which is the limitation finer-grained locking should fix.
