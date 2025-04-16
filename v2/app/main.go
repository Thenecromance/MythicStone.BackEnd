package main

import (
	"MythicStone/v2/core"
	apicontrolModule "MythicStone/v2/modules/apicontrol"
	mysqlModule "MythicStone/v2/modules/mysql"
	redisModule "MythicStone/v2/modules/redis"
	blizzardModule "MythicStone/v2/modules/remote/blizzard"
	cnModule "MythicStone/v2/modules/remote/cn"
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"
	playerservice "MythicStone/v2/services/player"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

func main() {

	app := fx.New(
		fx.Provide(
			core.New,
			apicontrolModule.New,
			//modules
			zapModule.New,
			cnModule.New,
			scheduleModule.New,
			mysqlModule.New,
			redisModule.New,

			blizzardModule.New,
			// service support
			playerservice.New,
		),

		fx.Invoke(core.Invoker),
		fx.WithLogger(func(mod *zapModule.Module) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: mod.Logger()}
		}),
	)
	app.Run()
	/* if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	} */
}
