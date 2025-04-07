package apicontroller

import "MythicStone/v2/Interface"

type Module struct {
}

// Run implements Interface.IModule.
func (m *Module) Run() error {
	panic("unimplemented")
}

// Name implements Interface.IModule.
func (m *Module) Name() string {
	panic("unimplemented")
}

func NewModule() Interface.IModule {
	return &Module{}
}
