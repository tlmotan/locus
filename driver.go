package main

import (
	"fmt"
	"time"
)

type driver struct {
	ID string `json:"id"`
	vehicle
	First    string      `json:"firstName"`
	Last     string      `json:"lastName"`
	State    DriverState `json:"state"`
	Location coordinates `json:"location"`

	// reservedFor is the passenger this driver is held for while Reserved.
	// The name starts with a lowercase letter, so encoding/json leaves it out
	// of the driver's JSON.
	reservedFor   *passenger
	reservedUntil time.Time

	// reservationNumber counts how many times this driver has been reserved.
	// It only goes up: release and expiry leave it alone, so an old number can
	// never become the current one again.
	reservationNumber int
}

type vehicle struct {
	CarPlate string  `json:"carPlate"`
	Brand    string  `json:"brand"`
	Model    string  `json:"model"`
	CarType  CarType `json:"carType"`
}

type DriverState int

const (
	Offline DriverState = iota
	Available
	Reserved
	OnTrip
)

func (s DriverState) String() string {
	switch s {
	case Offline:
		return "Offline"
	case Available:
		return "Available"
	case Reserved:
		return "Reserved"
	case OnTrip:
		return "OnTrip"
	default:
		return fmt.Sprintf("DriverState(%d)", int(s))
	}
}

func (s DriverState) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

// canChangeTo reports whether a driver in state s is allowed to move to the
// state to. It only answers the question; it does not change anything.
//
// The allowed changes are the arrows in diagrams/driver-state-machine.png:
//
//	Offline   -> Available
//	Available -> Reserved, Offline
//	Reserved  -> Available, OnTrip
//	OnTrip    -> Available
func (s DriverState) canChangeTo(to DriverState) bool {
	switch s {
	case Offline:
		return to == Available
	case Available:
		return to == Reserved || to == Offline
	case Reserved:
		return to == Available || to == OnTrip
	case OnTrip:
		return to == Available
	default:
		return false
	}
}

type CarType int

const (
	CarTypeSedan CarType = iota
	CarTypeSUV
	CarTypeHatchback
)

// String makes CarType print as its name. fmt calls this method
// automatically for %v and %s.
func (c CarType) String() string {
	switch c {
	case CarTypeSedan:
		return "Sedan"
	case CarTypeSUV:
		return "SUV"
	case CarTypeHatchback:
		return "Hatchback"
	default:
		return fmt.Sprintf("CarType(%d)", int(c))
	}
}

// MarshalText keeps the JSON output as "Sedan" instead of 0.
// encoding/json does not use String, it looks for this method.
func (c CarType) MarshalText() ([]byte, error) {
	return []byte(c.String()), nil
}

// constructor
func newDriver(id string, vehicle vehicle, firstName, lastName string, state DriverState, location coordinates) driver {
	return driver{
		ID:       id,
		vehicle:  vehicle,
		First:    firstName,
		Last:     lastName,
		State:    state,
		Location: location,
	}
}
