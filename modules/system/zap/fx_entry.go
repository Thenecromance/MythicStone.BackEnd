package zapModule

import (
	"MythicStone/global"
	"context"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

// New creates a new instance of the Module and registers lifecycle hooks.
func FxNew(lc fx.Lifecycle) *Module {
	m := &Module{}
	m.startUp(context.Background())
	lc.Append(fx.Hook{
		OnStop: m.shutdown,
	})

	return m
}
