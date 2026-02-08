//go:build fx
// +build fx

package playerservice

import (
	"MythicStone/global"
	"MythicStone/modules/storage"
	"MythicStone/modules/system/Events"
	"MythicStone/modules/system/logger"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	"MythicStone/services/state_machine"
	"MythicStone/services/top_rating"
	"github.com/dgraph-io/ristretto/v2"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle

	Storage storage.Storage
	CnApi   *cnModule.Module
	Event   *Events.Module
	Period  *periodservice.Service

	Converter *converterservice.Service
	TopRating *top_rating.Service
	STM       *state_machine.Service
}

type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := &Service{
		logger:    logger.GetLoggerByName("PlayerService"),
		storage:   p.Storage,
		period:    p.Period,
		api:       p.CnApi,
		converter: p.Converter,
		event:     p.Event,

		topRating: p.TopRating,
		stm:       p.STM,
	}
	cache, err := ristretto.NewCache(&ristretto.Config[string, CompressedDTO]{
		MaxCost:     350_000_000,
		NumCounters: 1_000_000,
		BufferItems: 64,
		Cost: func(value CompressedDTO) int64 {
			return int64(value.Length())
		},
	})
	if err != nil {
		panic(err)
	}

	s.playerDTOPool = cache

	dungeonCache, err := ristretto.NewCache(&ristretto.Config[string, CompressedDTO]{
		NumCounters: 1e6,
		MaxCost:     200_000, // 200MB（1 Cost ≈ 1 Byte）
		BufferItems: 64,
		Cost: func(value CompressedDTO) int64 {
			return int64(value.Length())
		},
	})
	if err != nil {
		panic(err)
	}

	s.dungeonDTOPool = dungeonCache
	periodCache, err := ristretto.NewCache(&ristretto.Config[string, CompressedDTO]{
		NumCounters: 1e6,
		MaxCost:     200_000, // 200MB（1 Cost ≈ 1 Byte）
		BufferItems: 64,
		Cost: func(value CompressedDTO) int64 {
			return int64(value.Length())
		},
	})
	if err != nil {
		panic(err)
	}
	s.periodDTOPool = periodCache

	p.Lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return Result{Service: s}, nil
}
