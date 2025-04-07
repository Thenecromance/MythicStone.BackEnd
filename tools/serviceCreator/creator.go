package serviceCreator

import "github.com/spf13/cobra"

var processCmd = &cobra.Command{
	Use:   "create",
	Short: "generate a new service",
	Long:  `Create a new service with the specified name and type`,
	Run: func(cmd *cobra.Command, args []string) {
		
	},
}

func createFolder(folder string) {

}

func createFile(file string) {

}

func writeContent(file string, content string) {

}
