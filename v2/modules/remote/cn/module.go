package cnModule

import (
	"context"

	"go.uber.org/fx"
)

type Module struct{}

func FxNew(lc fx.Lifecycle) *Module {
	m := &Module{}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})
	return m
}
