package converterservice

import (
	blizzardModule "MythicStone/v2/modules/remote/blizzard"
	zapModule "MythicStone/v2/modules/system/zap"

	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, log *zapModule.Module, api *blizzardModule.Module) *Service {
	s := &Service{
		logger: log.SugaredLogger(),
		api:    api,
	}

	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})

	return s
}
