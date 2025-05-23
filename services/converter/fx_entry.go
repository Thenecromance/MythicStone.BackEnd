package converterservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	cnModule "MythicStone/modules/thirdparty/cn"
	"context"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In

	Lc    fx.Lifecycle
	Log   Interface.LoggerModule
	Api   *blizzardModule.Module
	CnApi *cnModule.Module
}

type Result struct {
	fx.Out

	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := &Service{
		logger: p.Log.GetLoggerByName("converter"),
		api:    p.Api,
		cnapi:  p.CnApi,
	}
	s.onStart(context.Background())
	p.Lc.Append(fx.Hook{
		//OnStart: ,
		OnStop: s.onStop,
	})

	return Result{Service: s}, nil
}
