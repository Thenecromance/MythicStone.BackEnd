package main

import (
	"MythicStone/global"
	"MythicStone/modules/system/logger"
	"log"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	global.RootCmd.AddCommand(ServerCommand)
	global.RootCmd.AddCommand(InitConfigCommand)

}

var ServerCommand = &cobra.Command{
	Use:   "server",
	Short: "Mythic Stone stone server running command",
	Run:   RunServer,
}

var InitConfigCommand = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration file",
	Run: func(cmd *cobra.Command, args []string) {
		log.Println("Initializing configuration file...")
		viper.SetConfigType("dev.yaml")

		err := viper.SafeWriteConfig()
		if err != nil {
			logger.GetLoggerByName("config").Errorf("Failed to write config file: %v", err)
		}
		//viper.WriteConfig()
	},
}
