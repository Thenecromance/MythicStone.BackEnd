package main

import (
	"MythicStone/global"
	"MythicStone/tools/apiUpdater"
	"MythicStone/tools/creator"
	"log"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	global.RootCmd.AddCommand(ServerCommand)
	ServerCommand.AddCommand(InitConfigCommand)

	global.RootCmd.AddCommand(creator.Command)

	global.RootCmd.AddCommand(apiUpdater.Command)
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
		viper.SafeWriteConfig()

	},
}
