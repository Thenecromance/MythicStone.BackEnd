package playerservice

import (
	cnModule "MythicStone/v2/modules/remote/cn"
	storageModule "MythicStone/v2/modules/storage"
	zapModule "MythicStone/v2/modules/system/zap"
	"context"

	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle,
	logger *zapModule.Module,
	storage *storageModule.Module,
	cnapi *cnModule.Module,

) *Service {
	s := &Service{
		logger:  logger.SugaredLogger(),
		storage: storage,
		api:     cnapi,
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
