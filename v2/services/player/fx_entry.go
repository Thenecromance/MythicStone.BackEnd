package playerservice

import (
	cnModule "MythicStone/v2/modules/remote/cn"
	storageModule "MythicStone/v2/modules/storage"
	zapModule "MythicStone/v2/modules/system/zap"
	converterservice "MythicStone/v2/services/converter"
	"MythicStone/v2/services/player/model"
	"context"
	"github.com/bluele/gcache"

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
			//s.poLRU = lru.New(1000)

			s.poLRU = gcache.New(1000).
				LRU().
				Build()

			s.playerDTOLRU = gcache.New(1000).
				LRU().
				Build()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			// Cleanup the service

			return nil
		},
	})
	return s
}
