package main

import "fmt"

// interface
type DriverStore interface {
	GetDriver(id string) (*passenger, error)
}

type driver struct {
	ID string `json:"id"`
	vehicle
	First     string      `json:"firstName"`
	Last      string      `json:"lastName"`
	Available bool        `json:"isAvailable"`
	Location  coordinates `json:"location"`
}

type vehicle struct {
	CarPlate string  `json:"carPlate"`
	Brand    string  `json:"brand"`
	Model    string  `json:"model"`
	CarType  CarType `json:"carType"`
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
func newDriver(id string, vehicle vehicle, firstName, lastName string, location coordinates) driver {
	return driver{
		ID:        id,
		vehicle:   vehicle,
		First:     firstName,
		Last:      lastName,
		Available: true,
		Location:  location,
	}
}
