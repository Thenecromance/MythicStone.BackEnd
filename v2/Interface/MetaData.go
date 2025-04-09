package Interface

type MetaData struct {
	Name            string
	Desc            string
	RequestedModule []string
	Denpendices     map[string]IModule
}
