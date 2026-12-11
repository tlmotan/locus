# Locus

A ride-matching engine in Go that pairs passengers with the nearest available driver, built step by step from a simple linear search toward a concurrent, real-time, distributed system. Each step is driven by a limitation measured in the one before.

## Highlights

- **Found and fixed a double-booking race.** With 100 passengers competing for 5 drivers concurrently, the first version gave some drivers two passengers in 60 to 63 of 500 test runs, and `go test -race` flagged it on every run. Making the availability check and the reservation one atomic step under a mutex brought that to 0 of 500, with no data races across 100 `-race` runs.
- **Measured before optimising.** Benchmarks show the global lock holds matching at about 3 to 4 µs per match whether it runs on 1 or 8 CPUs, so extra cores add no throughput. That baseline is the target for finer-grained locking.
- **Real geography.** Distances use the Haversine formula, checked against a hand calculation (KLCC to Sunway Pyramid: 14.96 km). The reasons for choosing it over Pythagoras, flat approximation and Vincenty are written up in the engineering doc.
- **Tested from the bugs.** Table-driven unit tests, concurrent stress tests with goroutines and `sync.WaitGroup`, and benchmarks with `b.Loop()` and `b.RunParallel`.

## Architecture

The system being built (most of it is planned; see [Status](#status)):

![Locus target architecture](docs/locus-architecture.drawio.png)

Ride requests and driver locations arrive through a REST API and a WebSocket hub, and flow as events into a pool of matcher goroutines. For each request, a matcher gets nearby drivers from a grid spatial index, ranks them by road-network ETA, and reserves one atomically. Driver state is kept in Redis so that reservations stay correct across instances.

## Status

| Phase | State |
|-------|-------|
| 1. Sequential matching: Haversine distance, linear search, pointer-based reservation | Done |
| 2. Concurrent matching: race detection, mutex, concurrency tests, baseline benchmarks | In progress |
| 3. Real-time simulation: moving drivers, channels, event processing | Planned |
| 4. Geospatial indexing: grid index, radius expansion | Planned |
| 5. Road-network routing: Dijkstra, ETA-based matching | Planned |
| 6. Performance engineering: profiling, lock contention | Planned |
| 7. Backend infrastructure: REST, WebSockets, Redis | Planned |
| 8. Live dashboard and deployment | Planned |

## How matching works today

`matchPassenger` locks a mutex, checks that the passenger is still `Pending`, finds the nearest available driver with a linear search, and marks that driver unavailable before releasing the lock. Because the search and the reservation happen in the same critical section, two passengers can never claim the same driver.

## Run it

Requires Go 1.27 or later.

```bash
go run .                                           # demo: match two passengers
go test -v ./...                                   # unit and concurrency tests
go test -race -count=100 ./...                     # hunt for data races
go test -bench=. -run='^$' -benchmem -cpu=1,2,4,8  # benchmarks
```

## Docs

- [Engineering decisions](docs/ENGINEERING.md): distance formula, linear search, the race and its fix, and benchmarks, each with evidence.

## Built with

Go standard library only (`math`, `sync`, `testing`, `encoding/json`).
