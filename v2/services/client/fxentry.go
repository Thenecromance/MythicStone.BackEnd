package clientservice

import (
	zapModule "MythicStone/v2/modules/zap"
	"context"

	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *Service {
	s := &Service{
		logger: logger.SugaredLogger(),
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			s.logger.Info("Starting service...")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			s.logger.Info("Stopping service...")
			return nil
		},
	})

	return s
}
