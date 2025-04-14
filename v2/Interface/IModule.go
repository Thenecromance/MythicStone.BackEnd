package Interface

type IModule interface {
	// Initializer is a base interface that this module must implement.
	Initializer

	// Meta returns metadata about the module, such as version or author information.
	Meta() MetaData

	// Name returns the name of the module.
	Name() string

	// Run starts up the module (e.g., cron job or file watcher).
	// When the Core starts to run, the system will automatically process this code (e.g., go IModule.Run()).
	Run() error
}
