package Interface

type Initializer interface {
	Initialize() error
	ShutDown() error
}
