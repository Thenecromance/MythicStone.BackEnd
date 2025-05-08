package playerservice

import (
	cnModule "MythicStone/v2/modules/remote/cn"
	storageModule "MythicStone/v2/modules/storage"
	zapModule "MythicStone/v2/modules/system/zap"
	converterservice "MythicStone/v2/services/converter"
	"MythicStone/v2/services/player/model"
	"MythicStone/v2/utils/lru"
	"context"

	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle,
	logger *zapModule.Module,
	storage *storageModule.Module,
	cnApi *cnModule.Module,
	converter *converterservice.Service,
) *Service {
	s := &Service{
		logger:    logger.SugaredLogger(),
		storage:   storage,
		api:       cnApi,
		converter: converter,
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			s.storage.Migrate(model.Character{})
			s.poLRU = lru.New(1000)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			// Cleanup the service

			s.poLRU.Clear()
			return nil
		},
	})
	return s
}
