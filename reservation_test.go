package main

import "testing"

// TestDriverRemembersPassenger checks that a reserved driver knows which
// passenger it is held for, and forgets that passenger when it is released.
func TestDriverRemembersPassenger(t *testing.T) {
	pool := driverPool{
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
		},
	}
	p := passenger{ID: "passenger-1", Pickup: bukitJalilStadium}

	// Before any match the driver is held for nobody.
	if pool.drivers[0].reservedFor != nil {
		t.Fatalf("before match: reservedFor is %s, want nil", pool.drivers[0].reservedFor.ID)
	}

	d := pool.matchPassenger(&p)
	if d == nil {
		t.Fatalf("match: got nil, want driver-1")
	}

	// The driver must point at the real passenger, not at a copy.
	if d.reservedFor != &p {
		t.Errorf("after match: reservedFor does not point at passenger-1")
	}

	if err := pool.releaseDriver(d); err != nil {
		t.Fatalf("release: unexpected error: %v", err)
	}

	if d.reservedFor != nil {
		t.Errorf("after release: reservedFor is %s, want nil", d.reservedFor.ID)
	}
}
