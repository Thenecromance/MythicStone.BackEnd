package scheduleModule

import (
	"MythicStone/global"
	"MythicStone/modules/system/logger"

	"github.com/robfig/cron/v3"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle
}

type Result struct {
	fx.Out
	Module *Module
}

func FxNew(p Params) (Result, error) {
	m := &Module{
		logger:   logger.GetLoggerByName("schedule"),
		schedule: cron.New(cron.WithSeconds()),
	}

	p.Lc.Append(fx.Hook{
		OnStart: m.onStart,
		OnStop:  m.onStop,
	})

	return Result{Module: m}, nil
}
