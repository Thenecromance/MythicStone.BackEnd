// Auto-generated file
package ratedClientModule

import (
	"MythicStone/v2/Interface" // interface support do not edit
	"MythicStone/v2/global"
	"MythicStone/v2/initialize" // auto register support
	"net/http"
)

func init() {
	//auto register module to the system
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta Interface.MetaData // all module's meta data will be stored here
	// add your module specific fields here

	factory *clientFactory
}

// requestDependencies will request all of the dependencies for this module
// do not edit this function
func (m *Module) requestDependencies() {
	// add your module specific dependencies here

	// if the RequestedModule is nil, then don't need to do anything
	if m.meta.RequestedModule == nil {
		return
	}

	// initialize the dependices map
	m.meta.Dependencies = make(map[string]Interface.IModule)

	for _, moduleName := range m.meta.RequestedModule {
		ptr := global.GetModule(moduleName) // request the module from the engine then store all of the ptr in the map
		if ptr == nil {
			continue
		}
		m.meta.Dependencies[moduleName] = ptr
	}

}

// Initialize implements Interface.IModule.
func (m *Module) Initialize() error {
	m.requestDependencies()

	m.factory = initFactory(100) // initialize the client factory with 100 clients
	return nil
}

// ShutDown implements Interface.IModule.
func (m *Module) ShutDown() error {
	m.factory.close() // close all of the clients in the factory
	return nil
}

// Meta implements Interface.IModule.
func (m *Module) Meta() Interface.MetaData {
	return m.meta
}

// Name implements Interface.IModule.
func (m *Module) Name() string {
	return m.meta.Name
}

// Run implements Interface.IModule.
func (m *Module) Run() error {
	// if module need to run in a single thread(goroutine)
	// put it here
	return nil
}

func New() Interface.IModule {
	return &Module{
		meta: Interface.MetaData{
			Name:            "module.ratedClient",
			Desc:            "rated client support",
			RequestedModule: nil, // add your module dependencies here don't need to add "module." prefix
			// for example: []string{"ratedClient", "grom"}
		},
	}
}

//----------------------

func (m *Module) GetClient(clientType int) func(*http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		return m.factory.Do(clientType, req)
	}
}
