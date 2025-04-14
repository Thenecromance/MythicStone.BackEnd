package main

import (
	"MythicStone/v2/core"
	"MythicStone/v2/global"

	_ "MythicStone/v2/tools/creator"
	_ "MythicStone/v2/tools/raiderio"

	_ "MythicStone/v2/modules/config"
	_ "MythicStone/v2/modules/zap"
	"fmt"
	"os"

	/* _ "MythicStone/v2/modules/apiController"
	_ "MythicStone/v2/modules/apis/blizzardapi"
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
	Use:   "start server",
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
	},
}

func init() {
	global.RootCmd.AddCommand(ServerCommand)
}
func main() {

	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}
