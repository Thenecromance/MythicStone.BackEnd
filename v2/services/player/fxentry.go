package playerservice

import (
	zapModule "MythicStone/v2/modules/zap"
	"context"

	"go.uber.org/fx"
	"gorm.io/gorm"
)

func FxNew(lc fx.Lifecycle,
	logger *zapModule.Module,
	db *gorm.DB,
) *Service {
	s := &Service{
		logger: logger.SugaredLogger(),
		db:     db,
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
