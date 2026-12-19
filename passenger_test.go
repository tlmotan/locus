package main

import (
	"fmt"
	"math"
	"sync"
	"testing"
)

// TestHaversine checks that haversine returns the great-circle distance in
// kilometres between two coordinates. Results are compared within a threshold
// because floating-point distances are never exact.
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

// TestLinearSearch checks that linearSearch returns the nearest available
// driver to a pickup point and skips unavailable ones. It returns nil when no
// driver can be chosen, and the earlier driver in the slice wins a tie.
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
				{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-2",
		},
		{
			name:   "Nearest driver unavailable",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", State: Reserved, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
		{
			name:   "All drivers unavailable",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", State: Reserved, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", State: Reserved, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", State: Reserved, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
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
				{ID: "driver-1", State: Reserved, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", State: Reserved, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-3",
		},
		{
			name:   "Driver exactly at pickup",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.1579, Longitude: 101.7116}},
				{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
			},
			wantID: "driver-1",
		},
		{
			name:   "Two equally distant drivers",
			pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
			drivers: []driver{
				{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
				{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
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

// TestDriverReservation checks that linearSearch returns a pointer into the
// driver slice rather than a copy. Marking the returned driver unavailable
// must change the slice, so the next search picks a different driver.
func TestDriverReservation(t *testing.T) {
	// Initialise three available drivers.
	test := struct {
		pickup    coordinates
		drivers   []driver
		wantState DriverState
		wantID    string
	}{
		pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116},
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
			{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
			{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.047, Longitude: 101.6070}},
		},
		wantState: Reserved,
		wantID:    "driver-1",
	}

	// Find the nearest available driver.
	got := linearSearch(test.pickup, test.drivers)
	if got == nil {
		t.Fatalf("got nil, want a driver")
	}

	// Reserve the returned driver.
	got.State = Reserved

	// Assert that the original driver is reserved.
	// driver-2 (index 1) is the nearest, so check the slice itself, not got.
	if test.drivers[1].State != test.wantState {
		t.Errorf("got %v, want %v", test.drivers[1].State, test.wantState)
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

// TestCollision checks that two passengers matched one after the other never
// share a driver (no double-booking). Both drivers sit at the same location,
// so the second passenger must get driver-2 once driver-1 is taken.
func TestCollision(t *testing.T) {
	test := struct {
		name                   string
		drivers                []driver
		passengers             []passenger
		wantDriverIDPassenger1 string
		wantDriverIDPassenger2 string
		wantPassenger1Status   Status
		wantPassenger2Status   Status
		wantDriver1StatePass1  DriverState
		wantDriver2StatePass2  DriverState
	}{
		name: "Two passengers assigned to one driver. Double-booking.",
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
			{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
		},
		passengers: []passenger{
			{ID: "passenger-1", Pickup: coordinates{Latitude: 3.002771, Longitude: 101.541024}},
			{ID: "passenger-2", Pickup: coordinates{Latitude: 3.002771, Longitude: 101.541024}},
		},
		wantDriverIDPassenger1: "driver-1",
		wantDriverIDPassenger2: "driver-2",
		wantPassenger1Status:   Matched,
		wantPassenger2Status:   Matched,
		wantDriver1StatePass1:  Reserved,
		wantDriver2StatePass2:  Reserved,
	}
	pool := driverPool{
		drivers: test.drivers,
	}
	got := pool.matchPassenger(&test.passengers[0])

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

	if test.drivers[0].State != test.wantDriver1StatePass1 {
		t.Errorf("want %v, got %v", test.wantDriver1StatePass1, test.drivers[0].State)
	}

	newGot := pool.matchPassenger(&test.passengers[1])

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

	if test.drivers[1].State != test.wantDriver2StatePass2 {
		t.Errorf("want %v, got %v", test.wantDriver2StatePass2, test.drivers[1].State)
	}
}

// TestMatchPassengerNoDriverAvailable checks that matchPassenger returns nil
// when there is no driver to assign, and leaves the passenger unchanged:
// still Pending, with no assigned driver and no recorded distance.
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
				{ID: "driver-1", State: Reserved, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
				{ID: "driver-2", State: Reserved, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
			},
		},
	}

	for _, tt := range tests {
		pool := driverPool{
			drivers: tt.drivers,
		}
		t.Run(tt.name, func(t *testing.T) {
			p := passenger{ID: "passenger-1", Pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116}}

			got := pool.matchPassenger(&p)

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

// TestMatchPassengerRecordsDistance checks that a successful match stores the
// pickup-to-driver distance on the passenger.
func TestMatchPassengerRecordsDistance(t *testing.T) {
	// KLCC pickup, driver at Sunway Pyramid: 14.96 km, the same pair as TestHaversine.
	p := passenger{ID: "passenger-1", Pickup: coordinates{Latitude: 3.1579, Longitude: 101.7116}}
	drivers := []driver{
		{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
	}
	want := 14.96
	threshold := 0.01

	pool := driverPool{
		drivers: drivers,
	}
	if got := pool.matchPassenger(&p); got == nil {
		t.Fatalf("got nil, want driver-1")
	}

	if math.Abs(p.DistanceToAssignedDriver-want) > threshold || math.IsNaN(p.DistanceToAssignedDriver) {
		t.Errorf("DistanceToAssignedDriver: want %v, got %v", want, p.DistanceToAssignedDriver)
	}
}

// TestNewPassenger checks that newPassenger copies its arguments into the
// right fields and starts the passenger with no assigned driver.
func TestNewPassenger(t *testing.T) {
	pickup := coordinates{Latitude: 3.0671, Longitude: 101.6035}
	destination := coordinates{Latitude: 3.1579, Longitude: 101.7116}

	p := newPassenger("passenger-1", "Nurul", "Aisyah", Pending, pickup, destination)

	// A new passenger has no driver yet.
	if p.Status != Pending {
		t.Errorf("status: want %v, got %v", Pending, p.Status)
	}

	if p.ID != "passenger-1" || p.First != "Nurul" || p.Last != "Aisyah" {
		t.Errorf("identity: got %s %s %s", p.ID, p.First, p.Last)
	}

	if p.Pickup != pickup {
		t.Errorf("pickup: want %v, got %v", pickup, p.Pickup)
	}

	if p.Destination != destination {
		t.Errorf("destination: want %v, got %v", destination, p.Destination)
	}

	if p.AssignedDriver != nil {
		t.Errorf("AssignedDriver: want nil, got %s", p.AssignedDriver.ID)
	}

	if p.DistanceToAssignedDriver != 0 {
		t.Errorf("DistanceToAssignedDriver: want 0, got %v", p.DistanceToAssignedDriver)
	}
}

// TestConvertDegreeToRadian checks the degree-to-radian conversion against
// known angles, including zero and a negative angle.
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

// TestMatchPassengerAlreadyMatched checks that matching a passenger who is
// already Matched does nothing: it returns nil, reserves no second driver, and
// keeps the passenger's original assignment.
func TestMatchPassengerAlreadyMatched(t *testing.T) {
	test := struct {
		name             string
		passenger        passenger
		drivers          []driver
		wantDriverID     string
		wantDriver2State DriverState
	}{
		name:      "One passenger two available",
		passenger: newPassenger("passenger-1", "Timothy", "Tan", Pending, coordinates{Latitude: 3.002771, Longitude: 101.541024}, coordinates{Latitude: 3.1579, Longitude: 101.7116}),
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0750, Longitude: 101.5860}},
			{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0731, Longitude: 101.6070}},
		},
		wantDriverID:     "driver-1",
		wantDriver2State: Available,
	}

	pool := driverPool{
		drivers: test.drivers,
	}
	got := pool.matchPassenger(&test.passenger)

	if got == nil {
		t.Fatalf("got nil, want %s", test.wantDriverID)
	}

	if got.ID != test.wantDriverID {
		t.Errorf("want %s got %s", test.wantDriverID, got.ID)
	}

	gotSecondMatch := pool.matchPassenger(&test.passenger)

	if gotSecondMatch != nil {
		t.Errorf("got %s, want %v", gotSecondMatch.ID, nil)
	}

	if test.drivers[1].State != test.wantDriver2State {
		t.Errorf("got %v, want %v", test.drivers[1].State, test.wantDriver2State)
	}

	// The passenger must still point at the first driver in the slice.
	if test.passenger.AssignedDriver != &test.drivers[0] {
		t.Errorf("AssignedDriver no longer points to %s in the driver slice", test.wantDriverID)
	}
}

// TestReleaseDriver checks that releaseDriver follows the state rules: a
// reserved or on-trip driver becomes Available, and a driver in any other
// state is left unchanged and reported with an error.
func TestReleaseDriver(t *testing.T) {
	tests := []struct {
		name      string
		state     DriverState
		wantErr   bool
		wantState DriverState
	}{
		{name: "Reserved driver is released", state: Reserved, wantErr: false, wantState: Available},
		{name: "OnTrip driver is released", state: OnTrip, wantErr: false, wantState: Available},
		{name: "Offline driver is refused", state: Offline, wantErr: true, wantState: Offline},
		{name: "Available driver is refused", state: Available, wantErr: true, wantState: Available},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool := driverPool{
				drivers: []driver{
					{ID: "driver-1", State: tt.state, Location: bukitJalilStadium},
				},
			}
			d := &pool.drivers[0]

			err := pool.releaseDriver(d)

			if tt.wantErr && err == nil {
				t.Errorf("want an error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			// A refused release must leave the driver as it was.
			if d.State != tt.wantState {
				t.Errorf("state: got %v, want %v", d.State, tt.wantState)
			}
		})
	}

	t.Run("nil driver does nothing", func(t *testing.T) {
		pool := driverPool{}
		if err := pool.releaseDriver(nil); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

// TestMatchAfterRelease checks that a released driver can be matched again.
func TestMatchAfterRelease(t *testing.T) {
	pool := driverPool{
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
		},
	}
	first := passenger{ID: "passenger-1", Pickup: bukitJalilStadium}
	second := passenger{ID: "passenger-2", Pickup: bukitJalilStadium}

	d := pool.matchPassenger(&first)
	if d == nil {
		t.Fatalf("first match: got nil, want driver-1")
	}

	// The only driver is reserved, so the second passenger gets nobody.
	if got := pool.matchPassenger(&second); got != nil {
		t.Fatalf("second match before release: got %s, want nil", got.ID)
	}

	if err := pool.releaseDriver(d); err != nil {
		t.Fatalf("release: unexpected error: %v", err)
	}

	got := pool.matchPassenger(&second)
	if got == nil {
		t.Fatalf("second match after release: got nil, want driver-1")
	}
	if got.ID != "driver-1" {
		t.Errorf("second match after release: got %s, want driver-1", got.ID)
	}
}

func TestConcurrentMatching(t *testing.T) {
	var wg sync.WaitGroup

	test := struct {
		name                        string
		drivers                     []driver
		passengers                  []passenger
		wantPassengersMatchedAmount int
	}{
		name: "100 passengers at Bukit Jalil Stadium compete for 5 drivers",
		// Five available drivers, each at a clearly different distance from
		// the stadium (roughly 0.6, 1.1, 1.7, 2.2 and 2.8 km).
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
			{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0446, Longitude: 101.6912}},
			{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.0546, Longitude: 101.7062}},
			{ID: "driver-4", State: Available, Location: coordinates{Latitude: 3.0746, Longitude: 101.6912}},
			{ID: "driver-5", State: Available, Location: coordinates{Latitude: 3.0546, Longitude: 101.6662}},
		},
		passengers:                  pendingPassengers(100, bukitJalilStadium),
		wantPassengersMatchedAmount: 5,
	}
	// One pool shared by every goroutine, so they all wait on the same mutex.
	pool := driverPool{
		drivers: test.drivers,
	}
	for i := range test.passengers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.matchPassenger(&test.passengers[i])
		}()
	}
	wg.Wait()

	// create map here
	counts := make(map[string]int)
	for _, p := range test.passengers {
		if p.AssignedDriver != nil {
			counts[p.AssignedDriver.ID]++
		}
	}

	for id, n := range counts {
		if n > 1 {
			t.Errorf("%s has more than one passenger: %v", id, n)
		}
	}

	got := 0
	for _, p := range test.passengers {

		if p.Status == Matched {
			got++
		}
	}

	if got != test.wantPassengersMatchedAmount {
		t.Errorf("got %v, wanted %v", got, test.wantPassengersMatchedAmount)
	}
}

// TestConcurrentSamePassenger checks that many goroutines matching the same
// passenger at once reserve only one driver: exactly one call succeeds, and
// the passenger ends up Matched to the nearest driver.
func TestConcurrentSamePassenger(t *testing.T) {
	var wg sync.WaitGroup

	test := struct {
		name               string
		passenger          passenger
		drivers            []driver
		attempts           int
		wantAssignedDriver string
	}{
		name:      "1 pending passenger matched 100 times at once, 5 available drivers",
		passenger: passenger{ID: "passenger-1", Status: Pending, Pickup: bukitJalilStadium},
		// Every driver is available, so a second successful match would
		// reserve a second driver and the test would catch it.
		drivers: []driver{
			{ID: "driver-1", State: Available, Location: coordinates{Latitude: 3.0596, Longitude: 101.6912}},
			{ID: "driver-2", State: Available, Location: coordinates{Latitude: 3.0446, Longitude: 101.6912}},
			{ID: "driver-3", State: Available, Location: coordinates{Latitude: 3.0546, Longitude: 101.7062}},
			{ID: "driver-4", State: Available, Location: coordinates{Latitude: 3.0746, Longitude: 101.6912}},
			{ID: "driver-5", State: Available, Location: coordinates{Latitude: 3.0546, Longitude: 101.6662}},
		},
		attempts:           100,
		wantAssignedDriver: "driver-1",
	}

	// One pool shared by every goroutine, so they all wait on the same mutex.
	pool := driverPool{
		drivers: test.drivers,
	}

	// Each goroutine writes only to its own index, so the slice needs no lock.
	results := make([]*driver, test.attempts)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = pool.matchPassenger(&test.passenger)
		}()
	}
	wg.Wait()

	// Exactly one call may return a driver.
	successes := 0
	for _, d := range results {
		if d != nil {
			successes++
		}
	}
	if successes != 1 {
		t.Errorf("successful matches: got %d, want 1", successes)
	}

	// Exactly one driver may have been reserved.
	reserved := 0
	for _, d := range test.drivers {
		if d.State == Reserved {
			reserved++
		}
	}
	if reserved != 1 {
		t.Errorf("reserved drivers: got %d, want 1", reserved)
	}

	if test.passenger.Status != Matched {
		t.Errorf("status: got %v, want %v", test.passenger.Status, Matched)
	}

	if test.passenger.AssignedDriver == nil {
		t.Fatalf("AssignedDriver: got nil, want %s", test.wantAssignedDriver)
	}

	if test.passenger.AssignedDriver.ID != test.wantAssignedDriver {
		t.Errorf("AssignedDriver: got %s, want %s", test.passenger.AssignedDriver.ID, test.wantAssignedDriver)
	}
}

// TestConcurrentEnoughSupply checks that when there are as many drivers as
// passengers, concurrent matching leaves nobody out: every passenger is
// Matched, every driver is reserved, and no driver has two passengers.
func TestConcurrentEnoughSupply(t *testing.T) {
	var wg sync.WaitGroup

	test := struct {
		name        string
		drivers     []driver
		passengers  []passenger
		wantMatched int
	}{
		name:        "100 passengers at Bukit Jalil Stadium compete for 100 drivers",
		drivers:     generateDrivers(100, bukitJalilStadium, Available),
		passengers:  pendingPassengers(100, bukitJalilStadium),
		wantMatched: 100,
	}

	// One pool shared by every goroutine, so they all wait on the same mutex.
	pool := driverPool{
		drivers: test.drivers,
	}
	for i := range test.passengers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.matchPassenger(&test.passengers[i])
		}()
	}
	wg.Wait()

	// Count passengers per driver, and how many passengers were matched.
	counts := make(map[string]int)
	matched := 0
	for _, p := range test.passengers {
		if p.Status == Matched {
			matched++
		}
		if p.AssignedDriver == nil {
			t.Errorf("%s has no assigned driver", p.ID)
			continue
		}
		counts[p.AssignedDriver.ID]++
	}

	if matched != test.wantMatched {
		t.Errorf("matched passengers: got %d, want %d", matched, test.wantMatched)
	}

	for id, n := range counts {
		if n > 1 {
			t.Errorf("%s has more than one passenger: %d", id, n)
		}
	}

	// Every driver must have been reserved.
	for _, d := range test.drivers {
		if d.State != Reserved {
			t.Errorf("%s is %v, want %v", d.ID, d.State, Reserved)
		}
	}
}

// bukitJalilStadium is the shared pickup point for the concurrency tests.
var bukitJalilStadium = coordinates{Latitude: 3.0546, Longitude: 101.6912}

// pendingPassengers returns n Pending passengers, named passenger-1 to
// passenger-n, who all want to be picked up at the same place.
func pendingPassengers(n int, pickup coordinates) []passenger {
	passengers := make([]passenger, n)
	for i := range passengers {
		passengers[i] = passenger{
			ID:     fmt.Sprintf("passenger-%d", i+1),
			Status: Pending,
			Pickup: pickup,
		}
	}
	return passengers
}

// generateDrivers returns n drivers in the given state, named driver-1 to
// driver-n.
// Each one is about 110 m further north of start than the one before, so no
// two drivers are the same distance away.
func generateDrivers(n int, start coordinates, state DriverState) []driver {
	drivers := make([]driver, n)
	for i := range drivers {
		drivers[i] = driver{
			ID:    fmt.Sprintf("driver-%d", i+1),
			State: state,
			Location: coordinates{
				Latitude:  start.Latitude + 0.001*float64(i+1),
				Longitude: start.Longitude,
			},
		}
	}
	return drivers
}

func BenchmarkMatchPassenger(b *testing.B) {
	allDrivers := generateDrivers(100, bukitJalilStadium, Available)
	backup := make([]driver, len(allDrivers))
	copy(backup, allDrivers)
	pool := driverPool{
		drivers: allDrivers,
	}

	for b.Loop() {
		b.StopTimer()
		p := passenger{
			ID:     "some-passenger",
			Status: Pending,
			Pickup: bukitJalilStadium,
		}
		copy(allDrivers, backup)
		b.StartTimer()
		pool.matchPassenger(&p)
	}
}

func BenchmarkMatchPassengerParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		allDrivers := generateDrivers(100, bukitJalilStadium, Available)
		backup := make([]driver, len(allDrivers))
		copy(backup, allDrivers)
		// Each goroutine has its own pool, so no two goroutines share a mutex.
		pool := driverPool{
			drivers: allDrivers,
		}
		// One passenger per goroutine, reset every loop. A driver keeps a
		// pointer to its passenger, so a passenger created inside the loop
		// would be allocated on the heap each time, and the benchmark would
		// measure that allocation as well as the match.
		var p passenger
		for pb.Next() {
			p = passenger{
				Status: Pending,
				Pickup: bukitJalilStadium,
			}
			copy(allDrivers, backup)
			pool.matchPassenger(&p)
		}
	})
}

func BenchmarkMatchPassengerSharedPool(b *testing.B) {
	allDrivers := generateDrivers(100, bukitJalilStadium, Available)
	pool := driverPool{
		drivers: allDrivers,
	}
	b.RunParallel(func(pb *testing.PB) {
		// One passenger per goroutine, reset every loop, for the same reason
		// as in BenchmarkMatchPassengerParallel.
		var p passenger
		for pb.Next() {
			p = passenger{
				Status: Pending,
				Pickup: bukitJalilStadium,
			}
			d := pool.matchPassenger(&p)
			pool.releaseDriver(d)
		}
	})
}
