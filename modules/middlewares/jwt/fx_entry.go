//go:build fx

package jwtModule

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"MythicStone/modules/system/logger"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))

}

func FxNew(lc fx.Lifecycle) *Module {
	m := &Module{
		logger: logger.GetLoggerByName("jwt"),
	}
	lc.Append(fx.Hook{
		OnStart: m.onStart,
		OnStop:  m.onStop,
	})
	return m
}
func Invoker(e Interface.Engine, m *Module) {
	e.RegisterMiddleWares(m.MiddleWare())
}
