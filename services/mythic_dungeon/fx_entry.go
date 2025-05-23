//go:build fx
// +build fx

// Path: ../services/mythic_dungeon/fx_entry.go
package mythic_dungeonservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	scheduleModule "MythicStone/modules/schedule"
	storageModule "MythicStone/modules/storage"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	"context"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle

	Api     *blizzardModule.Module
	Storage *storageModule.Module
	Logger  Interface.LoggerModule
	Cron    *scheduleModule.Module
}
type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := New(
		p.Api,
		p.Logger.GetLoggerByName("dungeon service"),
		p.Storage,
	)

	s.scheduledUpdate()
	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			jId, _ := p.Cron.AddSchedule("0 0 5 * * 4", s.scheduledUpdate)
			s.jobIds = append(s.jobIds, jId)
			return s.onStart(ctx)
		},
		OnStop: func(ctx context.Context) error {
			for _, id := range s.jobIds {
				p.Cron.RemoveSchedule(id)
			}
			return s.onStop(ctx)
		},
	})
	return Result{Service: s}, nil
}
