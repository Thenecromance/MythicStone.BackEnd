// / Auto-generated file
package redisModule

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/initialize"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

func init() {
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta Interface.MetaData

	cli *redis.Client
	// add your module specific fields here
}

// Initialize implements Interface.IModule.
func (m *Module) Initialize() error {
	viper.GetString("redis.addr")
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
	return m.Meta().Name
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
			Name: "module.redis",
			Desc: "add your module description here",
		},
	}
}
