package storageModule

import (
	"MythicStone/global"
	zapModule "MythicStone/modules/system/zap"

	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle, log *zapModule.Module, db *gorm.DB, redis *redis.Client) *Module {

	storage := &Module{
		logger: log.SugaredLogger().Named("storage"),
		db:     db,
		redis:  redis,
	}
	lc.Append(fx.Hook{
		OnStart: storage.onStart,
		OnStop:  storage.onStop,
	})
	return storage
}
