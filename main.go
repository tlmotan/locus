package main
import "fmt"

type driver struct {
	ID string `json:"id"`
	Vehicle string `json:"vehicle"`
	FirstName string `json:"firstName"`
	LastName string `json:"lastName"`
	IsAvailable bool `json:"isAvailable"`
	coordinates
}

type coordinates struct {
	Latitude float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func main() {
	driver1 := driver{
		ID: "driver-1",
		Vehicle: "Perodua MyVi",
		FirstName: "Timothy",
		LastName: "Tan",
		IsAvailable: false,
		coordinates: coordinates{
			Latitude: 3.0041,
			Longitude: 101.5396,
		},

	}
	var name = driver1.FirstName + " " + driver1.LastName

	fmt.Printf("%s is at %.4f, %.4f\n", name, driver1.Latitude, driver1.Longitude)
}
