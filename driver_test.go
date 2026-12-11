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

// TestCanChangeTo checks every pair of driver states against the arrows in
// diagrams/driver-state-machine.png. Six changes are allowed; the other ten,
// including staying in the same state, must be refused.
func TestCanChangeTo(t *testing.T) {
	tests := []struct {
		name string
		from DriverState
		to   DriverState
		want bool
	}{
		// From Offline: a driver can only come online.
		{name: "Offline to Offline", from: Offline, to: Offline, want: false},
		{name: "Offline to Available", from: Offline, to: Available, want: true},
		{name: "Offline to Reserved", from: Offline, to: Reserved, want: false},
		{name: "Offline to OnTrip", from: Offline, to: OnTrip, want: false},

		// From Available: a driver is assigned a passenger or goes offline.
		{name: "Available to Offline", from: Available, to: Offline, want: true},
		{name: "Available to Available", from: Available, to: Available, want: false},
		{name: "Available to Reserved", from: Available, to: Reserved, want: true},
		{name: "Available to OnTrip", from: Available, to: OnTrip, want: false},

		// From Reserved: the ride is cancelled or the passenger gets in.
		{name: "Reserved to Offline", from: Reserved, to: Offline, want: false},
		{name: "Reserved to Available", from: Reserved, to: Available, want: true},
		{name: "Reserved to Reserved", from: Reserved, to: Reserved, want: false},
		{name: "Reserved to OnTrip", from: Reserved, to: OnTrip, want: true},

		// From OnTrip: the trip ends and the driver is free again.
		{name: "OnTrip to Offline", from: OnTrip, to: Offline, want: false},
		{name: "OnTrip to Available", from: OnTrip, to: Available, want: true},
		{name: "OnTrip to Reserved", from: OnTrip, to: Reserved, want: false},
		{name: "OnTrip to OnTrip", from: OnTrip, to: OnTrip, want: false},

		// A state that does not exist can go nowhere.
		{name: "unknown state to Available", from: DriverState(99), to: Available, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.from.canChangeTo(tt.to)
			if got != tt.want {
				t.Errorf("%v to %v: got %t, want %t", tt.from, tt.to, got, tt.want)
			}
		})
	}
}
