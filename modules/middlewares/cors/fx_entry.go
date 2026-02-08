//go:build fx

package corsModule

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew), fx.Invoke(Invoker))
	//global.Invokers = append(global.Invokers)
}

func FxNew(lc fx.Lifecycle) *Module {
	m := New()

	lc.Append(fx.Hook{
		OnStart: m.onStart,
	})
	return m
}

func Invoker(e Interface.Engine, m *Module) {
	e.RegisterMiddleWares(m.MiddleWare())
}
