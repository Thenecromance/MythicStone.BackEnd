package main

import (
	"MythicStone/v2/engine"
	"MythicStone/v2/global"
	apicontrolModule "MythicStone/v2/modules/apicontrol"
	mysqlModule "MythicStone/v2/modules/mysql"
	redisModule "MythicStone/v2/modules/redis"
	blizzardModule "MythicStone/v2/modules/remote/blizzard"
	cnModule "MythicStone/v2/modules/remote/cn"
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"
	blacklistservice "MythicStone/v2/services/blacklist"
	clientservice "MythicStone/v2/services/client"
	converterservice "MythicStone/v2/services/converter"
	playerservice "MythicStone/v2/services/player"
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

func init() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	global.RootCmd.AddCommand(ServerCommand)
	ServerCommand.AddCommand(InitConfigCommand)
}

var app *fx.App

var ServerCommand = &cobra.Command{
	Use:   "server",
	Short: "Mythic Stone stone server running command",
	Run:   FxApp,
}

var InitConfigCommand = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration file",
	Run: func(cmd *cobra.Command, args []string) {
		log.Println("Initializing configuration file...")
		viper.SafeWriteConfig()

	},
}

func registerLogicModule() fx.Option {
	return fx.Provide(

		// api modules
		cnModule.FxNew,
		blizzardModule.FxNew,
	)
}
func registerBaseModule() fx.Option {
	return fx.Provide(
		apicontrolModule.New,
		// modules
		zapModule.FxNew,
		scheduleModule.FxNew,
		mysqlModule.FxNew,
		redisModule.New,
	)
}
func registerServices() fx.Option {
	return fx.Provide(
		// service support
		converterservice.FxNew,
		clientservice.FxNew,
		playerservice.FxNew,
		blacklistservice.FxNew,
	)
}

func registerService() {

	app = fx.New(
		fx.Provide(
			engine.New,
		),
		registerLogicModule(),
		registerBaseModule(),
		registerServices(),
		fx.Invoke(engine.Invoker),
		fx.WithLogger(func(mod *zapModule.Module) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: mod.Logger()}
		}),
	)

}

func FxApp(cmd *cobra.Command, args []string) {
	registerService()

	app.Run()
}

func main() {
	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
