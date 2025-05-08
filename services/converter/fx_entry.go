package converterservice

import (
	"MythicStone/modules/remote/blizzard"
	"MythicStone/modules/remote/cn"
	"MythicStone/modules/system/zap"
	"go.uber.org/fx"
)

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
