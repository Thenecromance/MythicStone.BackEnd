package main

import (
	"MythicStone/v2/engine"
	"MythicStone/v2/global"
	zapModule "MythicStone/v2/modules/system/zap"
	pingservice "MythicStone/v2/services/ping"
	"fmt"

	"github.com/spf13/cobra"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

var app *fx.App

func buildService() {

	app = fx.New(
		fx.Provide(
			engine.New,
		),
		registerLogicModule(),
		registerBaseModule(),
		registerServices(),

		fx.Invoke(engine.Invoker),
		fx.Invoke(func(s *pingservice.Service) {}),

		fx.WithLogger(func(mod *zapModule.Module) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: mod.Logger()}
		}),
	)

}

func RunServer(cmd *cobra.Command, args []string) {
	buildService()

	app.Run()
}

func main() {
	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
