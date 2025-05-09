package cnModule

import (
	"MythicStone/global"
	"MythicStone/modules/remote/cn/helper"
	zapModule "MythicStone/modules/system/zap"
	"context"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle, log *zapModule.Module) *Module {
	m := &Module{
		cli:    helper.NewRatedClient(),
		logger: log.SugaredLogger().Named("cn api"),
	}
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
