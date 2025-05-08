package global

import "github.com/spf13/cobra"

var RootCmd = &cobra.Command{
	Use:   "",
	Short: "Mythic Stone",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}
