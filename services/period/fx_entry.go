//go:build fx
// +build fx

// Path: ../services/period/fx_entry.go
package periodservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	scheduleModule "MythicStone/modules/schedule"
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
	Lc     fx.Lifecycle
	Logger Interface.LoggerModule
	Api    *blizzardModule.Module
	Cron   *scheduleModule.Module
}

type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := New()
	s.api = p.Api
	s.logger = p.Logger.GetLoggerByName("period")
	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			s.updatePeriod()
			id, err := p.Cron.AddSchedule("0 0 5 * * 4", s.updatePeriod)
			if err != nil {
				return err
			}
			s.jobsId = append(s.jobsId, id)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			for _, id := range s.jobsId {
				p.Cron.RemoveSchedule(id)
			}
			return nil
		},
	})
	return Result{Service: s}, nil
}
