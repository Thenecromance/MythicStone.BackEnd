package main

import (
	"MythicStone/v2/core"
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

func main() {

	fx.New(
		fx.Provide(zapModule.New,
			scheduleModule.New,
			core.New,
		),

		fx.Invoke(core.Invoker),
		fx.WithLogger(func(mod *zapModule.Module) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: mod.Logger()}
		}),
	).Run()

	/* if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	} */
}
