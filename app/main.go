package main

import (
	"MythicStone/global"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/fx"
	"log"

	_ "net/http/pprof"
)

var app *fx.App

func initApp() {
	defer global.Clear()
	options := []fx.Option{
		/*fx.Provide(
			engine.FxNew,
		),
		fx.Invoke(engine.Invoker),
		fx.NopLogger,*/

		fx.NopLogger,
	}
	options = append(options, global.Providers...) // Append global.Providers
	options = append(options, global.Invokers...)  // Append global.Invokers
	app = fx.New(options...)                       // Pass options as variadic arguments

}

func RunServer(cmd *cobra.Command, args []string) {
	gin.SetMode(gin.ReleaseMode)

	gin.DisableConsoleColor()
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
	/*	go func() {
		_ = http.ListenAndServe(":6060", nil)
	}()*/

	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
