package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func main() {
	drivers := []driver{
		newDriver("driver-1", vehicle{
			CarPlate: "SYJ1234",
			Brand:    "Perodua",
			Model:    "MyVi",
			CarType:  CarTypeHatchback,
		}, "Ahmad", "Bukhari", coordinates{
			Latitude:  3.0750,
			Longitude: 101.5860,
		}),
		newDriver("driver-2", vehicle{
			CarPlate: "BJP5678",
			Brand:    "Proton",
			Model:    "X50",
			CarType:  CarTypeSUV,
		}, "Balakrishnan", "A/L Thivyan", coordinates{
			Latitude:  3.0731,
			Longitude: 101.6070,
		}),
		newDriver("driver-3", vehicle{
			CarPlate: "PQN9101",
			Brand:    "Proton",
			Model:    "Persona",
			CarType:  CarTypeSedan,
		}, "Edward", "Lee", coordinates{
			Latitude:  3.0470,
			Longitude: 101.5860,
		}),
	}

	b, err := json.MarshalIndent(drivers[0], "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(b))

	for _, d := range drivers {
		var name = d.First + " " + d.Last
		fmt.Printf("%s at location:\n", name)
		fmt.Printf("(Lat, Long): (%.4f, %.4f)\n", d.Location.Latitude, d.Location.Longitude)
		fmt.Printf("Driving a %s %s. \nCar number plate: %s\n\n", d.Brand, d.Model, d.vehicle.CarPlate)
	}

	// passenger travelling from Sunway University to KLCC
	p := newPassenger("passenger-1", "Nurul", "Aisyah", Pending,
		coordinates{
			Latitude:  3.0671,
			Longitude: 101.6035,
		},
		coordinates{
			Latitude:  3.1579,
			Longitude: 101.7116,
		})
	fmt.Printf("Passenger %s %s\n", p.First, p.Last)
	fmt.Printf("Pickup (Lat, Long): (%.4f, %.4f)\n", p.Pickup.Latitude, p.Pickup.Longitude)
	fmt.Printf("Destination (Lat, Long): (%.4f, %.4f)\n\n", p.Destination.Latitude, p.Destination.Longitude)

	// check distance
	var pointA = coordinates{
		Latitude:  3.1579,
		Longitude: 101.7116,
	}
	var pointB = coordinates{
		Latitude:  3.0731,
		Longitude: 101.6070,
	}
	fmt.Printf("Distance from KLCC to Sunway Pyramid: %.2f km\n", haversine(pointA, pointB))

	nearest := linearSearch(p.Pickup, drivers)

	if nearest == nil {
		fmt.Println("No drivers available")
	} else {
		fmt.Printf("Nearest driver: %s %s %t\n", nearest.First, nearest.Last, nearest.Available)
		nearest.Available = false
	}

	// skip case: the closest driver (driver-2) is unavailable
	nearest = linearSearch(p.Pickup, drivers)
	if nearest == nil {
		fmt.Println("No drivers available")
	} else {
		fmt.Printf("Nearest driver with %s unavailable: %s %s\n", drivers[1].ID, nearest.First, nearest.Last)
	}
}
