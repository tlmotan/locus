package main

import (
	"sync"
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

// TestReservationExpires checks that a reservation is kept until its deadline
// and is undone once the deadline is reached. The test moves a fake clock
// forward, so it does not have to wait.
func TestReservationExpires(t *testing.T) {
	current := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	pool := driverPool{
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
		},
		reservationTimeout: 15 * time.Second,
		now:                func() time.Time { return current },
	}
	p := passenger{ID: "passenger-1", Pickup: bukitJalilStadium}

	d := pool.matchPassenger(&p)
	if d == nil {
		t.Fatalf("match: got nil, want driver-1")
	}

	// One second before the deadline: nothing expires.
	current = current.Add(14 * time.Second)
	if got := pool.expireReservations(); got != 0 {
		t.Errorf("after 14s: expired %d reservations, want 0", got)
	}
	if d.State != Reserved {
		t.Errorf("after 14s: driver state is %v, want %v", d.State, Reserved)
	}

	// At the deadline: the driver is freed and the passenger waits again.
	current = current.Add(1 * time.Second)
	if got := pool.expireReservations(); got != 1 {
		t.Errorf("after 15s: expired %d reservations, want 1", got)
	}
	if d.State != Available {
		t.Errorf("after 15s: driver state is %v, want %v", d.State, Available)
	}
	if d.reservedFor != nil {
		t.Errorf("after 15s: driver is still held for %s", d.reservedFor.ID)
	}
	if !d.reservedUntil.IsZero() {
		t.Errorf("after 15s: reservedUntil is %v, want empty", d.reservedUntil)
	}
	if p.Status != Pending {
		t.Errorf("after 15s: passenger status is %v, want %v", p.Status, Pending)
	}
	if p.AssignedDriver != nil {
		t.Errorf("after 15s: passenger still has driver %s", p.AssignedDriver.ID)
	}
	if p.DistanceToAssignedDriver != 0 {
		t.Errorf("after 15s: distance is %v, want 0", p.DistanceToAssignedDriver)
	}
}

func TestExpiredDriverIsMatchedAgain(t *testing.T) {
	current := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	pool := driverPool{
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
		},
		reservationTimeout: 15 * time.Second,
		now:                func() time.Time { return current },
	}
	p := []passenger{
		{ID: "passenger-1", Pickup: bukitJalilStadium},
		{ID: "passenger-2", Pickup: bukitJalilStadium},
	}

	d1 := pool.matchPassenger(&p[0])

	if d1 == nil {
		t.Fatalf("match: got nil, want driver-1")
	}

	if d1.ID != "driver-1" {
		t.Errorf("Driver is not driver-1")
	}

	d2 := pool.matchPassenger(&p[1])
	if d2 != nil {
		t.Errorf("want nil, got %s. There so be no drivers available and is still reserved", d2.ID)
	}

	current = current.Add(15 * time.Second)

	d3 := pool.matchPassenger(&p[1])
	if d3 == nil {
		t.Fatalf("after 15s: got nil, want driver-1")
	}
	if d3.ID != "driver-1" {
		t.Errorf("after 15s: got %s, want driver-1", d3.ID)
	}

	// The driver is now held for passenger-2.
	if d3.reservedFor != &p[1] {
		t.Errorf("after 15s: driver is not held for passenger-2")
	}
	if p[1].Status != Matched {
		t.Errorf("after 15s: passenger-2 status is %v, want %v", p[1].Status, Matched)
	}

	// passenger-1 lost the driver and is waiting again.
	if p[0].Status != Pending {
		t.Errorf("after 15s: passenger-1 status is %v, want %v", p[0].Status, Pending)
	}
	if p[0].AssignedDriver != nil {
		t.Errorf("after 15s: passenger-1 still has driver %s", p[0].AssignedDriver.ID)
	}
}

// TestReservationNumberGoesUp checks that every reservation of a driver gets a
// higher number than the last, and that release and expiry do not change it.
func TestReservationNumberGoesUp(t *testing.T) {
	current := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	pool := driverPool{
		drivers:            generateDrivers(1, bukitJalilStadium, Available),
		reservationTimeout: 15 * time.Second,
		now:                func() time.Time { return current },
	}
	passengers := pendingPassengers(3, bukitJalilStadium)
	d := &pool.drivers[0]

	check := func(when string, want int) {
		t.Helper()
		if d.reservationNumber != want {
			t.Errorf("%s: reservation number is %d, want %d", when, d.reservationNumber, want)
		}
	}
	match := func(p *passenger) {
		t.Helper()
		if pool.matchPassenger(p) == nil {
			t.Fatalf("match %s: got nil, want driver-1", p.ID)
		}
	}

	check("before any match", 0)

	match(&passengers[0])
	check("first match", 1)

	if err := pool.releaseDriver(d); err != nil {
		t.Fatalf("release: unexpected error: %v", err)
	}
	check("after release", 1)

	match(&passengers[1])
	check("second match", 2)

	current = current.Add(15 * time.Second)
	if got := pool.expireReservations(); got != 1 {
		t.Fatalf("expire: freed %d drivers, want 1", got)
	}
	check("after expiry", 2)

	match(&passengers[2])
	check("third match", 3)
}

func TestConcurrentMatchingWithExpiry(t *testing.T) {
	var wg sync.WaitGroup
	ds := generateDrivers(50, bukitJalilStadium, Available)
	passengers := pendingPassengers(100, bukitJalilStadium)

	pool := driverPool{
		drivers:            ds,
		reservationTimeout: 1 * time.Nanosecond,
	}

	for i := range passengers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.matchPassenger(&passengers[i])
		}()
	}

	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.expireReservations()
		}()
	}
	wg.Wait()

	// Drivers and passengers must still agree: every reserved driver is held
	// for a matched passenger who points back at that same driver.
	for i := range pool.drivers {
		// Take the address: a copy would never equal AssignedDriver.
		driver := &pool.drivers[i]
		if driver.State != Reserved {
			continue
		}

		passenger := driver.reservedFor
		if passenger == nil {
			t.Errorf("%s is Reserved but held for nobody", driver.ID)
			continue
		}

		if passenger.Status != Matched {
			t.Errorf("%s is held for %s, whose status is %v, want %v", driver.ID, passenger.ID, passenger.Status, Matched)
		}

		if passenger.AssignedDriver != driver {
			t.Errorf("%s is held for %s, but that passenger does not point back at it", driver.ID, passenger.ID)
		}
	}

	// The same check from the passenger's side. It catches a passenger who is
	// still Matched after losing the driver, which the loop above cannot see.
	for i := range passengers {
		passenger := &passengers[i]
		if passenger.Status != Matched {
			continue
		}

		driver := passenger.AssignedDriver
		if driver == nil {
			t.Errorf("%s is Matched but has no driver", passenger.ID)
			continue
		}

		if driver.reservedFor != passenger {
			t.Errorf("%s is matched to %s, but that driver is not held for them", passenger.ID, driver.ID)
		}
	}
}
