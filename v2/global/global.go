package global

import (
	"MythicStone/v2/core"

	"github.com/spf13/cobra"
)

var (
	RootCmd *cobra.Command
	Engine  *core.Engine
)

func init() {
	initCommand()
}

func initCommand() {
	RootCmd = &cobra.Command{
		Use:   "root",
		Short: "Root command",
		Long:  `This is the root command`,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
}
