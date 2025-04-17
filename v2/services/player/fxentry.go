package playerservice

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
			// Initialize the service
			return nil
		},
		OnStop: func(ctx context.Context) error {
			// Cleanup the service
			return nil
		},
	})
	return s
}
