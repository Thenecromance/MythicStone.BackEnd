package serviceCreator

import "github.com/spf13/cobra"

var VersionCommand = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of MythicStone",
	Long:  `All software has versions. This is MythicStone's`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Println("MythicStone v0.1 -- HEAD")
	},
}
