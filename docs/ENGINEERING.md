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
| KLCC → Sunway Pyramid | Haversine (`findDistanceToDriver`) | (3.1579, 101.7116) | (3.0731, 101.6070) | 14.96 km (matches hand calculation) |

## Trade-off and consequences:
Haversine costs several trig operations per driver. It's fine for 3 drivers, but may lag off at ~100,000 drivers. (Untested)
### Future suggestions:
- future grid or index decision.
