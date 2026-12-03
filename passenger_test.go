package main

import (
	"math"
	"testing"
)

func TestHaversine(t *testing.T) {
	tests := []struct {
		name      string
		from, to  coordinates
		want      float64
		threshold float64
	}{
		{
			name:      "same point",
			from:      coordinates{Latitude: 3.002743154903774, Longitude: 101.54103677497083},
			to:        coordinates{Latitude: 3.002743154903774, Longitude: 101.54103677497083},
			want:      0,
			threshold: 0.000001,
		},
		{
			name:      "KLCC to Sunway Pyramid",
			from:      coordinates{Latitude: 3.1579, Longitude: 101.7116},
			to:        coordinates{Latitude: 3.0731, Longitude: 101.6070},
			want:      14.96,
			threshold: 0.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := haversine(tt.from, tt.to)
			if math.Abs(got-tt.want) > tt.threshold || math.IsNaN(got) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLinearSearch(t *testing.T) {
	tests := []struct {
		name    string
		pickup  coordinates
		drivers []driver
		wantID  string
	}{
		{
			name:   "All drivers available",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-2",
		},
		{
			name:   "Nearest driver unavailable",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: false, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
		{
			name:   "All drivers unavailable",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: false, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: false, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: false, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "",
		},
		{
			name:    "Empty driver slice",
			pickup:  coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{},
			wantID:  "",
		},
		{
			name:   "Only one available driver",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: false, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: false, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-3",
		},
		{
			name:   "Driver exactly at pickup",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.1579, Longitude: 101.7116}},
				{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
		{
			name:   "Two equally distant drivers",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := linearSearch(tt.pickup, tt.drivers)
			if tt.wantID == "" {
				if got != nil {
					t.Errorf("got %s, want nil", got.ID)
				}
				return
			}

			if got == nil {
				t.Fatalf("got nil, want %s", tt.wantID)
			}

			if got.ID != tt.wantID {
				t.Errorf("got %s, want %s", got.ID, tt.wantID)
			}
		})
	}
}

func TestDriverReservation(t *testing.T) {
	// Initialise three available drivers.
	test := struct {
		pickup           coordinates
		drivers          []driver
		wantAvailability bool
		wantID           string
	}{
		pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
		drivers: []driver{
			{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
			{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
			{ID: "driver-3", Available: true, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
		},
		wantAvailability: false,
		wantID:           "driver-1",
	}

	// Find the nearest available driver.
	got := linearSearch(test.pickup, test.drivers)
	if got == nil {
		t.Fatalf("got nil, want a driver")
	}

	// Change the returned driver's availability to false.
	got.Available = false

	// Assert that the original driver's availability is false.
	// driver-2 (index 1) is the nearest, so check the slice itself, not got.
	if test.drivers[1].Available != test.wantAvailability {
		t.Errorf("got %t, want %t", test.drivers[1].Available, test.wantAvailability)
	}

	// Perform another search.
	secondGot := linearSearch(test.pickup, test.drivers)
	if secondGot == nil {
		t.Fatalf("got nil, want %s", test.wantID)
	}

	// Assert that a different driver is returned
	if secondGot.ID != test.wantID {
		t.Errorf("got %s, want %s", secondGot.ID, test.wantID)
	}
}

func TestCollision(t *testing.T) {
	test := struct {
		name                   string
		drivers                []driver
		passengers             []passenger
		wantDriverIDPassenger1 string
		wantDriverIDPassenger2 string
	}{
		name: "Two passengers assigned to one driver. Double-booking.",
		drivers: []driver{
			{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
			{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
		},
		passengers: []passenger{
			{ID: "passenger-1", Pickup: coordinates{Latitude: 3.002771, Longitude: 101.541024}},
			{ID: "passenger-2", Pickup: coordinates{Latitude: 3.002771, Longitude: 101.541024}},
		},
		wantDriverIDPassenger1: "driver-1",
		wantDriverIDPassenger2: "driver-2",
	}

	got := matchPassenger(&test.passengers[0], test.drivers)

	if got == nil {
		t.Fatalf("got nil, want %s", test.wantDriverIDPassenger1)
	}

	if got.ID != test.wantDriverIDPassenger1 {
		t.Errorf("want %s, got %s", test.wantDriverIDPassenger1, got.ID)
	}

	newGot := matchPassenger(&test.passengers[1], test.drivers)

	if newGot == nil {
		t.Fatalf("got nil, want %s", test.wantDriverIDPassenger2)
	}

	if newGot.ID != test.wantDriverIDPassenger2 {
		t.Errorf("want %s, got %s. Double-assignment has occured", test.wantDriverIDPassenger2, newGot.ID)
	}

}
