package notes

type Truck interface {
	ID() string
	LoadCargo() error
	UnloadCargo() error
}
