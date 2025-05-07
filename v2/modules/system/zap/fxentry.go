//go:build fx

package zapModule

import (
	"context"
	"go.uber.org/fx"
)

// New creates a new instance of the Module and registers lifecycle hooks.
func FxNew(lc fx.Lifecycle) *Module {
	m := &Module{}
	m.startUp(context.Background())
	lc.Append(fx.Hook{
		OnStop: m.shutdown,
	})

	return m
}
