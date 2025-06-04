//go:build fx
// +build fx

package playerservice

import (
	"MythicStone/global"
	"MythicStone/models/model"
	"MythicStone/modules/storage"
	"MythicStone/modules/system/Events"
	"MythicStone/modules/system/logger"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	"context"

	"github.com/bluele/gcache"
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
	}
	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			s.storage.Migrate(model.Character{})
			s.poLRU = gcache.New(1000).LRU().Build()
			s.playerDTOLRU = gcache.New(1000).LRU().Build()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			// Cleanup the service
			return nil
		},
	})
	return Result{Service: s}, nil
}
