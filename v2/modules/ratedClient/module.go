package ratedClientModule

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/initialize"

	"golang.org/x/time/rate"
)

func init() {
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta     Interface.MetaData
	factory  *clientFactory
	limiters []*rate.Limiter
}

// Initialize implements Interface.IModule.
func (m *Module) Initialize() error {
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

// Run implements Interface.IModule.
func (m *Module) Run() error {
	// panic("unimplemented")

	// rated client don't need to be run
	// this is just a placeholder to satisfy the interface
	return nil
}

// Name implements Interface.IModule.
func (m *Module) Name() string {
	return "module.ratedClient"
}

func New() Interface.IModule {
	m := &Module{
		meta: Interface.MetaData{
			Name: "module.ratedClient",
			Desc: "Rated client module",
		},
		factory: newFactory(),
	}

	return m
}
