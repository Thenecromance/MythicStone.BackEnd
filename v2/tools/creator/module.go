package main

import (
	"fmt"
	"os"
	"text/template"

	"github.com/spf13/cobra"
)

var mod ModuleCreator
var ModuleCommand = &cobra.Command{
	Use:   "module",
	Short: "create a new module for MythicStone v2",
	Long:  `create a new module for MythicStone v2`,
	Run: func(cmd *cobra.Command, args []string) {
		loadModuleTemplate()
		createModule()
	},
}

func init() {
	ModuleCommand.PersistentFlags().StringVarP(&mod.ModuleName, "name", "n", "name of the module", "")
	ModuleCommand.MarkPersistentFlagRequired("name")

	ModuleCommand.PersistentFlags().StringVarP(&mod.Description, "description", "d", "add your module description here", "")

	CreatorCommand.AddCommand(ModuleCommand)
}

type ModuleCreator struct {
	Content     string
	ModuleName  string
	Description string
}

func loadModuleTemplate() {
	buf, err := os.ReadFile("template/module/module.tmpl")
	if err != nil {
		fmt.Println("read file error", err)
		return
	}
	mod.Content = string(buf)
}

func createModule() {
	tmpl := template.Must(template.New("code").Parse(mod.Content))

	os.Mkdir("./"+mod.ModuleName, os.ModePerm)
	outputFile, _ := os.Create("./" + mod.ModuleName + "/module.go")
	defer outputFile.Close()

	err := tmpl.Execute(outputFile, mod)
	if err != nil {
		fmt.Println("execute template error", err)
		return
	}
	fmt.Println("create module file success")
	fmt.Println("module name:", mod.ModuleName)
}
