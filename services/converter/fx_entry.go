package converterservice

import (
	"MythicStone/global"
	blizzardModule "MythicStone/modules/remote/blizzard"
	cnModule "MythicStone/modules/remote/cn"
	zapModule "MythicStone/modules/system/zap"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle, log *zapModule.Module, api *blizzardModule.Module, cnApi *cnModule.Module) *Service {
	s := &Service{
		logger: log.SugaredLogger(),
		api:    api,
		cnapi:  cnApi,
	}

	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})

	return s
}
