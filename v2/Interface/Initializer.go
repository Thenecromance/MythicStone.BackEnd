package Interface

type Initializer interface {
	// Initialize sets up the module or service before it starts running.
	Initialize() error
	// ShutDown gracefully stops the module or service and releases resources.
	ShutDown() error
}
