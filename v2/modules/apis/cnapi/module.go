// / Auto-generated file
package cnapiModule

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/initialize"
)

func init() {
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta Interface.MetaData
	// add your module specific fields here
}

// Initialize implements Interface.IModule.
func (m *Module) Initialize() error {
	// panic("unimplemented")
	return nil
}

// ShutDown implements Interface.IModule.
func (m *Module) ShutDown() error {
	// panic("unimplemented")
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
	m := &Module{
		meta: Interface.MetaData{
			Name: "module.cnapi",
			Desc: "all cn server api will be stored in this module",
		},
	}

	return m
}
