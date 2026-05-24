package notes

import (
	"errors"
	"fmt"
	"log"
)

type RegularTruck struct {
	id    string
	cargo int
}

type ElectricTruck struct {
	id      string
	cargo   int
	battery float64
}

var (
	errorNotImplemented = errors.New("Not implemented")
	errorTruckNotFound  = errors.New("Truck not found")
)

func (t *RegularTruck) LoadCargo() error {
	t.cargo += 100
	return nil
}

func (t *RegularTruck) ID() string {
	return t.id
}

func (t *RegularTruck) UnloadCargo() error {
	t.cargo = 0
	return nil
}

func (e *ElectricTruck) ID() string {
	return e.id
}

func (e *ElectricTruck) UnloadCargo() error {
	e.cargo = 0
	e.battery -= 10.0
	return nil
}

func (e *ElectricTruck) LoadCargo() error {
	e.cargo += 100
	e.battery -= 10.0
	return nil
}

func processTruck(truck Truck) error {
	// Process the truck
	fmt.Printf("Processing truck with ID: %s \n", truck.ID())
	if err := truck.LoadCargo(); err != nil {
		return fmt.Errorf("\nError loading the cargo: %w\n", err)
	}

	if err := truck.UnloadCargo(); err != nil {
		return fmt.Errorf("\nError unloading the cargo: %w\n", err)
	}

	return errorNotImplemented
}

func main() {

	trucks := []RegularTruck{
		{id: "Truck-1"},
		{id: "Truck-2"},
		{id: "Truck-3"},
	}

	// eTrucks := []ElectricTruck{
	// 	{id: "Truck-1", battery: 100.0},
	// 	{id: "Truck-2", battery: 80.0},
	// 	{id: "Truck-3", battery: 60.0},
	// }

	for _, truck := range trucks {
		// err := processTruck(truck)
		// if err != nil {
		// 	log.Fatalf("Error processing truck %s: %v", truck.id, err)
		// }
		fmt.Printf("Truck with ID %s arrived \n", truck.id)

		if err := processTruck(&truck); err != nil {
			// if errors.Is(err, errorNotImplemented) {
			// 	log.Printf("Processing for truck %s is not implemented yet.", truck.id)
			// 	continue
			// }
			// if errors.Is(err, errorTruckNotFound) {
			// 	log.Printf("Truck %s not found.", truck.id)
			// 	continue
			// }
			if errors.Is(err, errorTruckNotFound) {
				log.Fatalf("Error processing truck %s\n", err)
			}

			if errors.Is(err, errorTruckNotFound) {
				log.Fatalf("Error processing truck %s\n", err)
			}

			log.Printf("Truck %s left", truck.id)
		}
	}
}
