package main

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
	CarPlate string `json:"carPlate"`
	Brand    string `json:"brand"`
	Model    string `json:"model"`
	CarType  `json:"carType"`
}

type CarType string

const (
	CarTypeSedan     CarType = "Sedan"
	CarTypeSUV       CarType = "SUV"
	CarTypeHatchback CarType = "Hatchback"
)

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
