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
		fmt.Printf("(Lat, Long): (%.4f, %.4f)\n", d.Latitude, d.Longitude)
		fmt.Printf("Driving a %s %s. \nCar number plate: %s\n\n", d.Brand, d.Model, d.vehicle.CarPlate)
	}

	// check distance
	var pointA = coordinates{
		Latitude: 3.1579,
		Longitude: 101.7116,
	}
	var pointB = coordinates{
		Latitude: 3.0731,
		Longitude: 101.6070,
	}
	fmt.Printf("Distance from KLCC to Sunway Pyramid: %f\n", findDistanceToDriver(pointA, pointB)) 
}
