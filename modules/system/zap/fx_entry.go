package zapModule

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"context"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers,
		fx.Provide(
			fx.Annotate(
				FxNew,
				fx.As(new(Interface.LoggerModule)),
			),
		),
		fx.Provide(func(lm Interface.LoggerModule) *Module {
			return lm.(*Module)
		}),
		// ReigsterService(),
	)
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

/* func ReigsterService() fx.Option {
	instance := &Module{}
	var ServiceResult struct {
		fx.Out
		LoggerModule Interface.LoggerModule // 接口类型
		Concrete     *Module                // 具体类型
	}
	ServiceResult.LoggerModule = instance
	ServiceResult.Concrete = instance

	return fx.Provide(ServiceResult)
}
*/
// New creates a new instance of the Module and registers lifecycle hooks.
func FxNew(lc fx.Lifecycle) *Module {
	m := &Module{}
	m.onStart(context.Background())
	lc.Append(fx.Hook{
		// OnStart: m.onStart,
		OnStop: m.onStop,
	})

	return m
}
