package main

import "math"

const earthRadius int = 6371

type passenger struct {
	First string `json:"first"`
	Last  string `json:"last"`
	// let's assume for now only one passenger for each driver
	// PassengerPax int    `json:"passengerPax"`
	// AssignedDriver driver `json:"assignedDriver"`
	DistanceToAssignedDriver float64 `json:"distanceToAssignedDriver"`
	Status                   `json:"status"`
	coordinates
	destination
}

type Status int

const (
	Pending   Status = iota
	Available Status = 1
	Cancelled Status = 2
)

type destination struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func newPassenger(first, last string, passengerCoordinates coordinates, assignedDriver driver) passenger {
	return passenger{
		First: first,
		Last:  last,
		DistanceToAssignedDriver: findDistanceToDriver(
			passengerCoordinates,
			assignedDriver.coordinates),
	}
}

func findDistanceToDriver(passengerCoordinates, driverCoordinates coordinates) float64 {
	// Haversine Formula to find distance between two objects on a curved surface
	var passsengerLatRads = convertDegreeToRadian(passengerCoordinates.Latitude)
	var passengerLngRads = convertDegreeToRadian(passengerCoordinates.Longitude)

	var driverLatRads = convertDegreeToRadian(driverCoordinates.Latitude)
	var driverLngRads = convertDegreeToRadian(driverCoordinates.Longitude)

	var dLat = driverLatRads - passsengerLatRads
	var dLng = driverLngRads - passengerLngRads

	var a = math.Pow(math.Sin(dLat/2), 2)  + 
			math.Cos(passsengerLatRads) * math.Cos(driverLatRads) *
			math.Pow(math.Sin(dLng/2), 2)

	// Angle between two points as seen from Earth's centre
	var c = 2 * math.Atan2(math.Sqrt(a), math.Sqrt((1-a)))
	var distance = c * float64(earthRadius)

	return distance
}

func convertDegreeToRadian(degree float64) float64 {
	return degree * (math.Pi / 180)
}
