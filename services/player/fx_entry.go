package playerservice

import (
	"MythicStone/global"
	cnModule "MythicStone/modules/remote/cn"
	storageModule "MythicStone/modules/storage"
	zapModule "MythicStone/modules/system/zap"
	converterservice "MythicStone/services/converter"
	"MythicStone/services/player/model"
	"context"

	"github.com/bluele/gcache"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle,
	logger *zapModule.Module,
	storage *storageModule.Module,
	cnApi *cnModule.Module,
	converter *converterservice.Service,
) *Service {
	s := &Service{
		logger:    logger.SugaredLogger().Named("PlayerService"),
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
