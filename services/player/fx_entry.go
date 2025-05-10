package playerservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	cnModule "MythicStone/modules/remote/cn"
	storageModule "MythicStone/modules/storage"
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

type Params struct {
	fx.In
	Lc        fx.Lifecycle
	Logger    Interface.LoggerModule
	Storage   *storageModule.Module
	CnApi     *cnModule.Module
	Converter *converterservice.Service
}

type Result struct {
	fx.Out

	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := &Service{
		logger:    p.Logger.GetLoggerByName("PlayerService"),
		storage:   p.Storage,
		api:       p.CnApi,
		converter: p.Converter,
	}
	p.Lc.Append(fx.Hook{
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
	return Result{Service: s}, nil
}
