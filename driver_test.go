package main

import "testing"

// TestNewDriver checks that newDriver copies its arguments into the right
// fields and starts the driver as available.
func TestNewDriver(t *testing.T) {
	v := vehicle{CarPlate: "SYJ1234", Brand: "Perodua", Model: "MyVi", CarType: CarTypeHatchback}
	location := coordinates{Latitude: 3.0750, Longitude: 101.5860}

	d := newDriver("driver-1", v, "Ahmad", "Bukhari", location)

	if d.ID != "driver-1" || d.First != "Ahmad" || d.Last != "Bukhari" {
		t.Errorf("identity: got %s %s %s", d.ID, d.First, d.Last)
	}

	if d.vehicle != v {
		t.Errorf("vehicle: want %v, got %v", v, d.vehicle)
	}

	if d.Location != location {
		t.Errorf("location: want %v, got %v", location, d.Location)
	}

	// A new driver must start available, or it can never be matched.
	if !d.Available {
		t.Errorf("Available: want true, got false")
	}
}
