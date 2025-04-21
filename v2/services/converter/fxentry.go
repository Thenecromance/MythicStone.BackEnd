package converterservice

import (
	zapModule "MythicStone/v2/modules/zap"
	"context"

	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, log *zapModule.Module) *Service {
	s := &Service{
		logger: log.SugaredLogger(),
	}

	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})

	return s
}
