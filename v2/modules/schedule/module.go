package schedule

type Module struct{}

// Name implements Interface.IModule.
func (m *Module) Name() string {
	return "module.schedule"
}

func NewModule() *Module {
	return &Module{}
}
