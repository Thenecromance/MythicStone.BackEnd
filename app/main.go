package main

import (
	"MythicStone/engine"
	"MythicStone/global"
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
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
		//fx.NopLogger,
	}
	options = append(options, global.Providers...) // Append global.Providers
	options = append(options, global.Invokers...)  // Append global.Invokers
	app = fx.New(options...)                       // Pass options as variadic arguments

}

func RunServer(cmd *cobra.Command, args []string) {
	if err := viper.ReadInConfig(); err != nil {
		panic(fmt.Errorf("fail to read config: %s", err))
	}
	initApp()
	defer viper.WriteConfig()
	if err := app.Err(); err != nil {
		log.Fatal(err)
	}
	app.Run()

}

func main() {
	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
