package scheduleModule

import (
	zapModule "MythicStone/v2/modules/system/zap"
	"context"

	"github.com/robfig/cron/v3"
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *Module {
	m := &Module{
		_logger:  logger.SugaredLogger(),
		schedule: cron.New(cron.WithSeconds()),
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			m._logger.Info("initialize schedule modules...")
			m.schedule.Start()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			m._logger.Info("stop schedule modules...")
			m.schedule.Stop()
			return nil
		},
	})

	return m
}
