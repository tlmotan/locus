package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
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
		}, "Ahmad", "Bukhari", Available, coordinates{
			Latitude:  3.0750,
			Longitude: 101.5860,
		}),
		newDriver("driver-2", vehicle{
			CarPlate: "BJP5678",
			Brand:    "Proton",
			Model:    "X50",
			CarType:  CarTypeSUV,
		}, "Balakrishnan", "A/L Thivyan", Available, coordinates{
			Latitude:  3.0731,
			Longitude: 101.6070,
		}),
		newDriver("driver-3", vehicle{
			CarPlate: "PQN9101",
			Brand:    "Proton",
			Model:    "Persona",
			CarType:  CarTypeSedan,
		}, "Edward", "Lee", Available, coordinates{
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

	pool := driverPool{
		drivers:            drivers,
		reservationTimeout: 15 * time.Second,
	}
	nearest := pool.matchPassenger(&p)

	if nearest == nil {
		fmt.Println("No drivers available")
	} else {
		fmt.Printf("%s %s is %v with driver %s %s, %.2f km away\n",
			p.First, p.Last, p.Status, nearest.First, nearest.Last, p.DistanceToAssignedDriver)
	}

	// skip case: a second passenger at the same pickup (Sunway University),
	// travelling to Mid Valley. The closest driver (driver-2) is now taken,
	// so the next nearest one must be assigned.
	p2 := newPassenger("passenger-2", "Wei Jie", "Lim", Pending,
		coordinates{
			Latitude:  3.0671,
			Longitude: 101.6035,
		},
		coordinates{
			Latitude:  3.1176,
			Longitude: 101.6776,
		})

	nearest = pool.matchPassenger(&p2)
	if nearest == nil {
		fmt.Println("No drivers available")
	} else {
		fmt.Printf("%s %s is %v with driver %s %s, %.2f km away (%s was already taken)\n",
			p2.First, p2.Last, p2.Status, nearest.First, nearest.Last, p2.DistanceToAssignedDriver, drivers[1].ID)
	}
}
