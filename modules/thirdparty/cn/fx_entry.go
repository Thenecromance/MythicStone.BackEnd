package cnModule

import (
	"MythicStone/global"
	"MythicStone/modules/system/logger"
	"MythicStone/modules/thirdparty/cn/helper"
	"context"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle
}

type Result struct {
	fx.Out
	Module *Module
}

func FxNew(p Params) (Result, error) {
	m := &Module{
		cli:    helper.NewRatedClient(),
		logger: logger.GetLoggerByName("netease api"),
	}
	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})
	return Result{Module: m}, nil
}
