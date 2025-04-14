package main

import (
	"MythicStone/v2/core"
	"MythicStone/v2/global"
	_ "MythicStone/v2/tools/creator"
	_ "MythicStone/v2/tools/raiderio"
	"fmt"
	"os"

	blizzardModule "MythicStone/v2/modules/apis/blizzard"
	"MythicStone/v2/modules/apis/blizzard/class"
	_ "MythicStone/v2/modules/config"
	_ "MythicStone/v2/modules/zap"

	/* _ "MythicStone/v2/modules/apiController"

	_ "MythicStone/v2/modules/apis/cnapi"
	_ "MythicStone/v2/modules/auth" */
	_ "MythicStone/v2/modules/ratedClient"
	_ "MythicStone/v2/modules/schedule"

	_ "MythicStone/v2/initialize"

	"github.com/spf13/cobra"
)

// load sequence should be :
// 1. core
// 2. modules
// 3. services
// 4. run

var ServerCommand = &cobra.Command{
	Use:   "server",
	Short: "run the server with options",

	Run: func(cmd *cobra.Command, args []string) {
		engine := core.New()
		global.Engine = engine
		// due to this version's engine does not using dependency injection
		// we need to add modules manually
		// in the future, we will use dependency injection to add modules
		// and remove this part

		// start the engine
		engine.Run()
		fmt.Println("Test")
		// Simplified logger retrieval using global.GetModuleAs
		if blizzard, ok := global.GetModuleAs[*blizzardModule.Module]("module.blizzard"); ok {
			fmt.Println(blizzard.Name())
			if clssAPI, ok := blizzard.GetApi("playable-class").(*class.ClassApi); ok {
				fmt.Println(clssAPI)
				fmt.Println(clssAPI.ClassesIndex())
			} else {
				fmt.Println("Error")
			}
		} else {
			fmt.Print("Shit")
			return
		}

	},
}

func init() {
	global.RootCmd.AddCommand(ServerCommand)
	global.Logger.Info("Initialize ")
}
func main() {

	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}
