package main

import (
	"MythicStone/engine"
	"MythicStone/global"

	"fmt"

	"github.com/spf13/cobra"
	"go.uber.org/fx"
)

var app *fx.App

func initApp() {
	defer global.Clear()
	options := []fx.Option{
		fx.Provide(
			engine.FxNew,
		),
		fx.Invoke(engine.Invoker),
	}
	options = append(options, global.Providers...) // Append global.Providers
	options = append(options, global.Invokers...)  // Append global.Invokers
	app = fx.New(options...)                       // Pass options as variadic arguments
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
