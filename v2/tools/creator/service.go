package main

import "github.com/spf13/cobra"

var ServiceCommand = &cobra.Command{
	Use:   "service",
	Short: "create a new service for MythicStone v2",
	Long:  `create a new service for MythicStone v2`,
	Run: func(cmd *cobra.Command, args []string) {
		// fmt.Println("hello world")
	},
}

func init() {
	RootCommand.AddCommand(ServiceCommand)
}
