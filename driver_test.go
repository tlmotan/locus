package main

import "testing"

// TestNewDriver checks that newDriver copies its arguments into the right
// fields, including the state it is given.
func TestNewDriver(t *testing.T) {
	v := vehicle{CarPlate: "SYJ1234", Brand: "Perodua", Model: "MyVi", CarType: CarTypeHatchback}
	location := coordinates{Latitude: 3.0750, Longitude: 101.5860}

	d := newDriver("driver-1", v, "Ahmad", "Bukhari", Available, location)

	if d.ID != "driver-1" || d.First != "Ahmad" || d.Last != "Bukhari" {
		t.Errorf("identity: got %s %s %s", d.ID, d.First, d.Last)
	}

	if d.vehicle != v {
		t.Errorf("vehicle: want %v, got %v", v, d.vehicle)
	}

	if d.Location != location {
		t.Errorf("location: want %v, got %v", location, d.Location)
	}

	if d.State != Available {
		t.Errorf("State: want %v, got %v", Available, d.State)
	}
}
