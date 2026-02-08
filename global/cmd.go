package global

import "github.com/spf13/cobra"

var RootCmd = &cobra.Command{
	Short: "Mythic Stone",
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}
