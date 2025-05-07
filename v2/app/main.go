package main

import (
	"MythicStone/v2/engine"
	"MythicStone/v2/global"
	pingservice "MythicStone/v2/services/ping"
	playerservice "MythicStone/v2/services/player"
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

		fx.Invoke(engine.Invoker),
		fx.Invoke(playerservice.Invoker),
		fx.Invoke(pingservice.Invoker),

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
