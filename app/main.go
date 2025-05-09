package main

import (
	"MythicStone/engine"
	"MythicStone/global"
	periodservice "MythicStone/services/period"
	pingservice "MythicStone/services/ping"
	playerservice "MythicStone/services/player"
	"fmt"

	"github.com/spf13/cobra"
	"go.uber.org/fx"
)

var app *fx.App

func initApp() {

	app = fx.New(
		fx.Provide(
			engine.New,
		),
		logicModules(),
		systemModules(),
		services(),

		fx.Invoke(engine.Invoker,
			playerservice.Invoker,
			periodservice.Invoker,
			pingservice.Invoker),

		/* fx.WithLogger(func(mod *zapModule.Module) fxevent.Logger {
			l := &fxevent.ZapLogger{
				Logger: mod.Logger(),
			}
			l.UseLogLevel(zapcore.DebugLevel)
			return l
		}), */
	)
}

func RunServer(cmd *cobra.Command, args []string) {
	initApp()

	app.Run()
}

func main() {
	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
