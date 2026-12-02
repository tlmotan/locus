package main

import (
	"math"
)

const earthRadius int = 6371

type passenger struct {
	First                    string  `json:"first"`
	Last                     string  `json:"last"`
	DistanceToAssignedDriver float64 `json:"distanceToAssignedDriver"`
	Status                   `json:"status"`
	Pickup                   coordinates `json:"pickup"`
	Destination              coordinates `json:"destination"`
}

type Status int

const (
	Pending   Status = iota
	Available Status = 1
	Cancelled Status = 2
)

func newPassenger(first, last string, status Status, pickupCoordinates coordinates, destination coordinates) passenger {
	return passenger{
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

func linearSearch(pickupLocation coordinates, drivers []driver) (driver, bool) {
	// linear search to find the nearest driver
	var nearestDriver driver
	var found = false
	var minNearest = math.Inf(1)

	for _, d := range drivers {
		if !d.Available {
			continue
		}

		var distance = haversine(pickupLocation, d.Location)
		if distance < minNearest {
			nearestDriver = d
			minNearest = distance
			found = true
		}
	}

	return nearestDriver, found
}
