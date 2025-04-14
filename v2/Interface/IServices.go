package Interface

type IService interface {
	// Initialize sets up the service before it starts running.
	Initializer
	// Meta returns metadata about the service, such as version or author information.
	Meta() MetaData
	// Name returns the name of the service.
	Name() string
	// API returns a list of APIs exposed by the service.
	API() APIList
}
