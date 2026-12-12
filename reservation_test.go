package main

import (
	"testing"
	"time"
)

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

func TestDriverTimeout(t *testing.T) {
	start := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name              string
		pool              driverPool
		wantReservedUntil time.Time
	}{
		{name: "Driver with 15-second reservation timeout ",
			pool: driverPool{
				drivers: []driver{
					{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
				},
				reservationTimeout: 15 * time.Second,
				now:                func() time.Time { return start },
			},
			wantReservedUntil: start.Add(15 * time.Second),
		},
		{
			name: "No timeout leaves the deadline empty",
			pool: driverPool{
				drivers: []driver{
					{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
				},
				reservationTimeout: 0,
			},
			wantReservedUntil: time.Time{},
		},
	}

	// Take each row by its address. A plain "for _, tt := range tests" would
	// copy the row, and with it the pool's mutex, which go vet warns about.
	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			// A fresh passenger for every row: once matched, a passenger
			// cannot be matched again.
			p := passenger{ID: "passenger-1", Pickup: bukitJalilStadium}

			d := tt.pool.matchPassenger(&p)
			if d == nil {
				t.Fatalf("match: got nil, want driver-1")
			}

			if !d.reservedUntil.Equal(tt.wantReservedUntil) {
				t.Errorf("reservedUntil: got %v, want %v", d.reservedUntil, tt.wantReservedUntil)
			}
		})
	}
}
