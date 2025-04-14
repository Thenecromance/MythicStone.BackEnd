package Interface

type MetaData struct {
	// Name is the module's name, used for registering the module.
	Name string
	// Desc provides a description of the module's purpose or usage.
	Desc string
	// RequestedModule lists the names of other modules that this module depends on.
	RequestedModule []string
	// Denpendices maps the names of dependent modules to their respective implementations.
	Denpendices map[string]IModule
}
