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
| Pythagoras (raw lat/lng) | | |
| Flat approximation (equirectangular) | | |
| Haversine | | |
| Vincenty | | |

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
- Returns `(driver, bool)`. The bool is `false` when no driver is available, because an empty `driver` on its own can't be told apart from a real one.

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
| driver-2 unavailable | driver-1 |
| No drivers available | no match (`false`) |
| Empty driver list | no match (`false`) |

## Trade-off and consequences:
This is the baseline to compare against once spatial indexing is introduced. Every search checks every driver, so the cost grows with the number of drivers. (Not benchmarked yet)
