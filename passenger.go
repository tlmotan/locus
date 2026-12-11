package main

import (
	"fmt"
	"math"
	"sync"
)

// const
const earthRadius int = 6371

type passenger struct {
	ID                       string      `json:"id"`
	First                    string      `json:"first"`
	Last                     string      `json:"last"`
	DistanceToAssignedDriver float64     `json:"distanceToAssignedDriver"`
	Status                   Status      `json:"status"`
	Pickup                   coordinates `json:"pickup"`
	Destination              coordinates `json:"destination"`
	AssignedDriver           *driver
}

type driverPool struct {
	drivers []driver
	mu      sync.Mutex
}

type Status int

const (
	Pending Status = iota
	Matched
	InRide
	Cancelled
)

func (s Status) String() string {
	switch s {
	case Cancelled:
		return "Cancelled"
	case InRide:
		return "InRide"
	case Matched:
		return "Matched"
	case Pending:
		return "Pending"
	default:
		return fmt.Sprintf("Status(%d)", int(s))
	}
}

func newPassenger(id, first, last string, status Status, pickupCoordinates coordinates, destination coordinates) passenger {
	return passenger{
		ID:                       id,
		First:                    first,
		Last:                     last,
		DistanceToAssignedDriver: 0,
		Status:                   status,
		Pickup:                   pickupCoordinates,
		Destination:              destination,
	}
}

func haversine(from, to coordinates) float64 {
	// Haversine Formula to find distance between two objects on a curved surface
	var fromLatRads = convertDegreeToRadian(from.Latitude)
	var fromLngRads = convertDegreeToRadian(from.Longitude)

	var toLatRads = convertDegreeToRadian(to.Latitude)
	var toLngRads = convertDegreeToRadian(to.Longitude)

	var dLat = toLatRads - fromLatRads
	var dLng = toLngRads - fromLngRads

	var a = math.Pow(math.Sin(dLat/2), 2) +
		math.Cos(fromLatRads)*math.Cos(toLatRads)*
			math.Pow(math.Sin(dLng/2), 2)

	// Angle between two points as seen from Earth's centre
	var c = 2 * math.Atan2(math.Sqrt(a), math.Sqrt((1-a)))
	var distance = c * float64(earthRadius)

	return distance
}

func convertDegreeToRadian(degree float64) float64 {
	return degree * (math.Pi / 180)
}

func linearSearch(pickupLocation coordinates, drivers []driver) *driver {
	// linear search to find the nearest driver
	var nearestDriver *driver
	var minNearest = math.Inf(1)

	for i := range drivers {
		if drivers[i].State != Available {
			continue
		}

		distanceToDriver := haversine(pickupLocation, drivers[i].Location)
		if distanceToDriver < minNearest {

			nearestDriver = &drivers[i]
			minNearest = distanceToDriver
		}
	}

	return nearestDriver
}

func (pool *driverPool) matchPassenger(p *passenger) *driver {
	pool.mu.Lock()
	defer pool.mu.Unlock()

	if p.Status != Pending {
		return nil
	}

	d := linearSearch(p.Pickup, pool.drivers)

	if d != nil {
		d.State = Reserved
		p.Status = Matched
		p.DistanceToAssignedDriver = haversine(p.Pickup, d.Location)
		p.AssignedDriver = d
	}

	return d
}

func (pool *driverPool) releaseDriver(d *driver) {
	pool.mu.Lock()
	defer pool.mu.Unlock()

	if d == nil {
		return
	}

	d.State = Available
}
