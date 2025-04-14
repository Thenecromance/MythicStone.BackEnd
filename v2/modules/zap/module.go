// Auto-generated file
package zapModule

import (
	"MythicStone/v2/Interface" // interface support do not edit
	"MythicStone/v2/global"
	"MythicStone/v2/initialize" // auto register support

	"go.uber.org/zap"
)

func init() {
	//auto register module to the system
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta Interface.MetaData // all module's meta data will be stored here
	// add your module specific fields here

	_logger *zap.SugaredLogger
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

	// load zap config by viper.....
	m._logger = zap.Must(getConfig().Build()).Sugar()

	m.Logger().Info("zap logger initialized")
	return nil
}

// ShutDown implements Interface.IModule.
func (m *Module) ShutDown() error {
	// sync the data before release

	return m._logger.Sync()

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
			Name:            "module.zap",
			Desc:            "zap logger suppport",
			RequestedModule: nil, // add your module dependencies here don't need to add "module." prefix
			// for example: []string{"ratedClient", "grom"}
		},
	}
}

//---------------------------- module's specific function ----------------------------//
// add your module specific function here

// Logger will return the logger instance
// just easily to share the logger instance
// but still need to care about the it's life cycle still be controlled by the module
func (m *Module) Logger() Interface.ILogger {
	return m._logger
}
