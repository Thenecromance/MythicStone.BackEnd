//go:build fx

package jwtModule

import (
	"MythicStone/Interface"
	"MythicStone/engine"
	"MythicStone/global"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle, logger Interface.LoggerModule) *Module {
	m := &Module{
		logger: logger.GetLoggerByName("jwt"),
	}
	lc.Append(fx.Hook{
		OnStart: m.onStart,
		OnStop:  m.onStop,
	})
	return m
}

func Invoker(e *engine.Engine, m *Module) {
	e.LoadMiddleWare(m.MiddleWare())
}
