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
		name                         string
		drivers                      []driver
		passengers                   []passenger
		wantDriverIDPassenger1       string
		wantDriverIDPassenger2       string
		wantPassenger1Status         Status
		wantPassenger2Status         Status
		wantDriver1AvailabilityPass1 bool
		wantDriver2AvailabilityPass2 bool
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
		wantDriverIDPassenger1:       "driver-1",
		wantDriverIDPassenger2:       "driver-2",
		wantPassenger1Status:         Matched,
		wantPassenger2Status:         Matched,
		wantDriver1AvailabilityPass1: false,
		wantDriver2AvailabilityPass2: false,
	}

	got := matchPassenger(&test.passengers[0], test.drivers)

	if got == nil {
		t.Fatalf("got nil, want %s", test.wantDriverIDPassenger1)
	}

	if got.ID != test.wantDriverIDPassenger1 {
		t.Errorf("want %s, got %s", test.wantDriverIDPassenger1, got.ID)
	}

	if test.passengers[0].Status != test.wantPassenger1Status {
		t.Errorf("want %v, got %v", test.wantPassenger1Status, test.passengers[0].Status)
	}

	// The passenger must point at the driver inside the slice, not at a copy.
	if test.passengers[0].AssignedDriver != &test.drivers[0] {
		t.Errorf("passenger-1 AssignedDriver does not point to %s in the driver slice", test.wantDriverIDPassenger1)
	}

	if test.drivers[0].Available != test.wantDriver1AvailabilityPass1 {
		t.Errorf("want %t, got %t", test.wantDriver1AvailabilityPass1, test.drivers[0].Available)
	}

	newGot := matchPassenger(&test.passengers[1], test.drivers)

	if newGot == nil {
		t.Fatalf("got nil, want %s", test.wantDriverIDPassenger2)
	}

	if newGot.ID != test.wantDriverIDPassenger2 {
		t.Errorf("want %s, got %s. Double-assignment has occured", test.wantDriverIDPassenger2, newGot.ID)
	}

	if test.passengers[1].Status != test.wantPassenger2Status {
		t.Errorf("want %v, got %v", test.wantPassenger2Status, test.passengers[1].Status)
	}

	if test.passengers[1].AssignedDriver != &test.drivers[1] {
		t.Errorf("passenger-2 AssignedDriver does not point to %s in the driver slice", test.wantDriverIDPassenger2)
	}

	if test.drivers[1].Available != test.wantDriver2AvailabilityPass2 {
		t.Errorf("want %t, got %t", test.wantDriver2AvailabilityPass2, test.drivers[1].Available)
	}
}

func TestMatchPassengerNoDriverAvailable(t *testing.T) {
	tests := []struct {
		name    string
		drivers []driver
	}{
		{name: "nil driver slice", drivers: nil},
		{name: "empty driver slice", drivers: []driver{}},
		{
			name: "all drivers unavailable",
			drivers: []driver{
				{ID: "driver-1", Available: false, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", Available: false, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := passenger{ID: "passenger-1", Pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116}}

			got := matchPassenger(&p, tt.drivers)

			if got != nil {
				t.Errorf("got %s, want nil", got.ID)
			}

			// A failed match must leave the passenger untouched.
			if p.Status != Pending {
				t.Errorf("status: want %v, got %v", Pending, p.Status)
			}

			if p.AssignedDriver != nil {
				t.Errorf("AssignedDriver: want nil, got %s", p.AssignedDriver.ID)
			}

			if p.DistanceToAssignedDriver != 0 {
				t.Errorf("DistanceToAssignedDriver: want 0, got %v", p.DistanceToAssignedDriver)
			}
		})
	}
}

func TestMatchPassengerRecordsDistance(t *testing.T) {
	// KLCC pickup, driver at Sunway Pyramid: 14.96 km, the same pair as TestHaversine.
	p := passenger{ID: "passenger-1", Pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116}}
	drivers := []driver{
		{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
	}
	want := 14.96
	threshold := 0.01

	if got := matchPassenger(&p, drivers); got == nil {
		t.Fatalf("got nil, want driver-1")
	}

	if math.Abs(p.DistanceToAssignedDriver-want) > threshold || math.IsNaN(p.DistanceToAssignedDriver) {
		t.Errorf("DistanceToAssignedDriver: want %v, got %v", want, p.DistanceToAssignedDriver)
	}
}

func TestNewPassenger(t *testing.T) {
	pickup := coordinates{Latitude: 3.0671, Longitude: 101.6035}
	destination := coordinates{Latitude: 3.1579, Longitude: 101.7116}

	p := newPassenger("passenger-1", "Nurul", "Aisyah", Pending, pickup, destination)

	if p.ID != "passenger-1" || p.First != "Nurul" || p.Last != "Aisyah" {
		t.Errorf("identity: got %s %s %s", p.ID, p.First, p.Last)
	}

	if p.Pickup != pickup {
		t.Errorf("pickup: want %v, got %v", pickup, p.Pickup)
	}

	if p.Destination != destination {
		t.Errorf("destination: want %v, got %v", destination, p.Destination)
	}

	// A new passenger has no driver yet.
	if p.Status != Pending {
		t.Errorf("status: want %v, got %v", Pending, p.Status)
	}

	if p.AssignedDriver != nil {
		t.Errorf("AssignedDriver: want nil, got %s", p.AssignedDriver.ID)
	}

	if p.DistanceToAssignedDriver != 0 {
		t.Errorf("DistanceToAssignedDriver: want 0, got %v", p.DistanceToAssignedDriver)
	}
}

func TestConvertDegreeToRadian(t *testing.T) {
	tests := []struct {
		name   string
		degree float64
		want   float64
	}{
		{name: "zero", degree: 0, want: 0},
		{name: "right angle", degree: 90, want: math.Pi / 2},
		{name: "half turn", degree: 180, want: math.Pi},
		{name: "negative", degree: -90, want: -math.Pi / 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertDegreeToRadian(tt.degree)
			if math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMatchPassengerAlreadyMatched(t *testing.T) {
	test := struct {
		name                    string
		passenger               passenger
		drivers                 []driver
		wantDriverID            string
		wantDriver2Availability bool
	}{
		name:      "One passenger two available",
		passenger: newPassenger("passenger-1", "Timothy", "Tan", Pending, coordinates{Latitude: 3.002771, Longitude: 101.541024}, coordinates{Latitude: 3.1579, Longitude: 101.7116}),
		drivers: []driver{
			{ID: "driver-1", Available: true, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
			{ID: "driver-2", Available: true, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
		},
		wantDriverID:            "driver-1",
		wantDriver2Availability: true,
	}

	got := matchPassenger(&test.passenger, test.drivers)

	if got == nil {
		t.Fatalf("got nil, want %s", test.wantDriverID)
	}

	if got.ID != test.wantDriverID {
		t.Errorf("want %s got %s", test.wantDriverID, got.ID)
	}

	gotSecondMatch := matchPassenger(&test.passenger, test.drivers)

	if gotSecondMatch != nil {
		t.Errorf("got %s, want %v", gotSecondMatch.ID, nil)
	}

	if test.drivers[1].Available != test.wantDriver2Availability {
		t.Errorf("got %t, want %t", test.drivers[1].Available, test.wantDriver2Availability)
	}

	// The passenger must still point at the first driver in the slice.
	if test.passenger.AssignedDriver != &test.drivers[0] {
		t.Errorf("AssignedDriver no longer points to %s in the driver slice", test.wantDriverID)
	}
}
