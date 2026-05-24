package main

import (
	"errors"
	"fmt"
	"log"

)

type error interface {
	Error() string
}

type Truck struct {
	id string
}

var (
	errorNotImplemented = errors.New("Not implemented")
	errorTruckNotFound  = errors.New("Truck not found")
)

func (t *Truck) LoadCargo() error {
	return errorTruckNotFound
}

func (t *Truck) UnloadCargo() error {
	return errorTruckNotFound
}

func processTruck(truck Truck) error {
	// Process the truck
	fmt.Printf("Processing truck with ID: %s \n", truck.id)
	if err := truck.LoadCargo(); err != nil {
		return fmt.Errorf("\nError loading the cargo: %w\n", err)
	}

	if err := truck.UnloadCargo(); err != nil {
		return fmt.Errorf("\nError unloading the cargo: %w\n", err)
	}

	return errorNotImplemented
}

func main() {

	trucks := []Truck{
		{id: "Truck-1"},
		{id: "Truck-2"},
		{id: "Truck-3"},
	}

	for _, truck := range trucks {
		// err := processTruck(truck)
		// if err != nil {
		// 	log.Fatalf("Error processing truck %s: %v", truck.id, err)
		// }
		fmt.Printf("Truck with ID %s arrived \n", truck.id)

		if err := processTruck(truck); err != nil {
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
	}
}
