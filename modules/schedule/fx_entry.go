package scheduleModule

import (
	zapModule "MythicStone/modules/system/zap"

	"github.com/robfig/cron/v3"
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *Module {
	m := &Module{
		_logger:  logger.SugaredLogger(),
		schedule: cron.New(cron.WithSeconds()),
	}

	lc.Append(fx.Hook{
		OnStart: m.onStart,
		OnStop:  m.onStop,
	})

	return m
}
