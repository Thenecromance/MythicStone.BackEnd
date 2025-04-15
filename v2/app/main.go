package main

import (
	"MythicStone/v2/core"
	blizzardModule "MythicStone/v2/modules/apis/blizzard"
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"
	"fmt"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

func main() {

	fx.New(
		fx.Provide(zapModule.New,
			scheduleModule.New,
			core.New,

			blizzardModule.New,
		),

		fx.Invoke(core.Invoker, func(mod *blizzardModule.Module) {
			fmt.Println(string(mod.PlayableClass.Index()))

		}),
		fx.WithLogger(func(mod *zapModule.Module) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: mod.Logger()}
		}),
	).Run()

	/* if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	} */
}
