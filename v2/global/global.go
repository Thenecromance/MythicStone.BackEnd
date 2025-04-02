package global

import "github.com/spf13/cobra"

var (
	rootCmd *cobra.Command
)

func init() {
	rootCmd = &cobra.Command{
		Use:   "root",
		Short: "Root command",
		Long:  `This is the root command`,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
}
