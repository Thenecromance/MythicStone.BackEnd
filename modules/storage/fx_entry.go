package storageModule

import (
	"MythicStone/Interface"
	"MythicStone/global"

	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc    fx.Lifecycle
	Log   Interface.LoggerModule
	DB    *gorm.DB
	Redis *redis.Client `optional:"true"`
}
type Result struct {
	fx.Out
	Module *Module
}

func FxNew(p Params) (Result, error) {

	storage := &Module{
		logger: p.Log.GetLoggerByName("storage"),
		db:     p.DB,
	}
	if p.Redis != nil {
		storage.redis = p.Redis
	} else {
		storage.logger.Warn("Redis not set, using db only")
	}

	p.Lc.Append(fx.Hook{
		OnStart: storage.onStart,
		OnStop:  storage.onStop,
	})
	return Result{Module: storage}, nil
}
