// Path: ../services/period/fx_entry.go
package periodservice

import (
	"MythicStone/global"
	blizzardModule "MythicStone/modules/remote/blizzard"
	scheduleModule "MythicStone/modules/schedule"
	zapModule "MythicStone/modules/system/zap"
	"context"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle,
	_logger *zapModule.Module,
	api *blizzardModule.Module,
	cron *scheduleModule.Module,
) *Service {
	s := New()
	s.api = api
	s.logger = _logger.SugaredLogger().Named("[period]")

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			s.updatePeriod()
			//every thursday at 10:00
			id, err := cron.AddSchedule("0 0 5 * * 4", s.updatePeriod)
			if err != nil {
				return err
			}
			s.jobsId = append(s.jobsId, id)

			return nil
		},
		OnStop: func(ctx context.Context) error {
			for _, id := range s.jobsId {
				cron.RemoveSchedule(id)
			}
			return nil
		},
	})
	return s
}
