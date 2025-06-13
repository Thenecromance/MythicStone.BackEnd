//go:build fx
// +build fx

package playerservice

import (
	"MythicStone/global"
	"MythicStone/models/model"
	mem_cache "MythicStone/modules/cache/local"
	redis_cache "MythicStone/modules/cache/redis"
	"MythicStone/modules/database"
	"MythicStone/modules/encoding/MsgPackEncoding"
	"MythicStone/modules/storage"
	"MythicStone/modules/system/Events"
	"MythicStone/modules/system/logger"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle

	Storage storage.Storage
	CnApi   *cnModule.Module
	Event   *Events.Module
	Period  *periodservice.Service

	Converter *converterservice.Service

	Mem      *mem_cache.MemoryCache
	Redis    *redis_cache.RedisCache
	DB       database.Persistence
	Encoding *MsgPackEncoding.MsgPackCompressor
}

type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := &Service{
		logger: logger.GetLoggerByName("PlayerService"),
		//storage:   p.Storage,
		period:    p.Period,
		api:       p.CnApi,
		converter: p.Converter,
		event:     p.Event,

		mem:      p.Mem,
		redis:    p.Redis,
		db:       p.DB,
		encoding: p.Encoding,

		batches: make(chan *model.Character, 1000),
	}
	p.Lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return Result{Service: s}, nil
}
