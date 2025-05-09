package scheduleModule

import (
	"MythicStone/global"
	zapModule "MythicStone/modules/system/zap"

	"github.com/robfig/cron/v3"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *Module {
	m := &Module{
		logger:   logger.SugaredLogger(),
		schedule: cron.New(cron.WithSeconds()),
	}

	lc.Append(fx.Hook{
		OnStart: m.onStart,
		OnStop:  m.onStop,
	})

	return m
}
