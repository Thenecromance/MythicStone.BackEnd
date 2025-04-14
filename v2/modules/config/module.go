// Auto-generated file
package configModule

import (
	"MythicStone/v2/Interface" // interface support do not edit
	"MythicStone/v2/global"
	"MythicStone/v2/initialize" // auto register support

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

func init() {
	//auto register module to the system
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta Interface.MetaData // all module's meta data will be stored here
	// add your module specific fields here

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

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			viper.SafeWriteConfig()
			// config file not found; ignore error if desired
		} else {
			// config file was found but another error was produced
			panic(err)
		}
	}

	return nil
}

// ShutDown implements Interface.IModule.
func (m *Module) ShutDown() error {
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

	// when the config file changes, read it again
	viper.OnConfigChange(func(e fsnotify.Event) {
		if err := viper.ReadInConfig(); err != nil {
			panic(err)
		}
	})
	viper.WatchConfig()

	return nil
}

func New() Interface.IModule {
	return &Module{
		meta: Interface.MetaData{
			Name:            "module.config",
			Desc:            "viper config support",
			RequestedModule: nil, // add your module dependencies here don't need to add "module." prefix
			// for example: []string{"ratedClient", "grom"}
		},
	}
}
