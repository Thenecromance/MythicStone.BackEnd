package creator

import (
	"fmt"
	"os"
	"text/template"

	"github.com/spf13/cobra"
)

var (
	Command = &cobra.Command{
		Use:   "create",
		Short: "creator",
		Long:  `creator`,
		Run: func(cmd *cobra.Command, args []string) {

		},
	}

	serviceCommand = &cobra.Command{
		Use:   "service",
		Short: "create service",
		Run: func(cmd *cobra.Command, args []string) {
			mkService()
			for name, tmpl := range file_tmpl {
				parseTmpl("service", name, tmpl)
			}
		},
	}

	moduleCommand = &cobra.Command{
		Use:   "module",
		Short: "create service",
		Run: func(cmd *cobra.Command, args []string) {
			mkModule()
		},
	}
)

var (
	name string
)

func init() {
	{
		Command.AddCommand(serviceCommand)
		serviceCommand.PersistentFlags().StringVarP(&name, "name", "n", "", "name of the service")
	}
	{
		Command.AddCommand(moduleCommand)
		moduleCommand.PersistentFlags().StringVarP(&name, "name", "n", "", "name of the module")
	}
}

func mkModule() {
	mkdir("module")
}
func mkService() {
	mkdir("service")
}
func mkdir(path string) {
	// Implement the logic to create a directory
	folderPath := fmt.Sprintf("./%s/%s", path, name)
	fmt.Printf("Creating directory: %s\n", folderPath)
	os.MkdirAll(folderPath, os.ModePerm)
}

func parseTmpl(folder, fileName, tmpl string) {
	t, err := template.New("tmpl").Parse(tmpl)
	if err != nil {
		fmt.Printf("Error parsing template: %v\n", err)
		return
	}

	filePath := fmt.Sprintf("./%s/%s/%s", folder, name, fileName)
	file, err := os.Create(filePath)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer file.Close()

	err = t.Execute(file, map[string]string{
		"Path":        filePath,
		"PackageName": name,
	})
	if err != nil {
		fmt.Printf("Error executing template: %v\n", err)
		return
	}

	fmt.Printf("Template written to %s\n", filePath)
}

//go run . create service -n name
