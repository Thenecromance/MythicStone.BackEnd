package scheduleModule

import (
	"MythicStone/Interface"
	"MythicStone/global"

	"github.com/robfig/cron/v3"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle, logger Interface.LoggerModule) *Module {
	m := &Module{
		logger:   logger.GetLoggerByName("schedule"),
		schedule: cron.New(cron.WithSeconds()),
	}

	lc.Append(fx.Hook{
		OnStart: m.onStart,
		OnStop:  m.onStop,
	})

	return m
}
