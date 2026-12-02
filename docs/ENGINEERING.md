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
| Find and reserve are two separate steps | Two searches can both return the same driver before either marks it unavailable. | Not a problem with one search at a time; needs solving before concurrency. |
