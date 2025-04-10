package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var CreatorCommand = &cobra.Command{
	Use:   "creator",
	Short: "create a new module or service for MythicStone v2",
	Long:  `create a new module or service for MythicStone v2`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func main() {
	// RootCommand.Execute()
	if err := CreatorCommand.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
