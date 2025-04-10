package main

import (
	"fmt"
	"os"
	"text/template"

	"github.com/spf13/cobra"
)

var ServiceCommand = &cobra.Command{
	Use:   "service",
	Short: "create a new service for MythicStone v2",
	Long:  `create a new service for MythicStone v2`,
	Run: func(cmd *cobra.Command, args []string) {
		loadServiceTemplate()
		createService()
	},
}

func init() {
	ServiceCommand.PersistentFlags().StringVarP(&sc.ServiceName, "name", "n", "name of the module", "")
	ServiceCommand.MarkPersistentFlagRequired("name")

	ServiceCommand.PersistentFlags().StringVarP(&sc.Description, "description", "d", "add your module description here", "")

	CreatorCommand.AddCommand(ServiceCommand)
}

var sc ServiceCreator

type ServiceCreator struct {
	serviceTmpl *template.Template
	apiTmpl     *template.Template
	ServiceName string
	Description string
}

func loadServiceTemplate() {
	buf, err := os.ReadFile("template/service/service.tmpl")
	if err != nil {
		fmt.Println("read file error", err)
		return
	}
	sc.serviceTmpl = template.Must(template.New("service").Parse(string(buf)))

	buf, err = os.ReadFile("template/service/api/entry.tmpl")
	if err != nil {
		fmt.Println("read file error", err)
		return
	}
	sc.apiTmpl = template.Must(template.New("api").Parse(string(buf)))

}

func createService() {
	os.Mkdir("./"+sc.ServiceName, os.ModePerm)
	os.Mkdir("./"+sc.ServiceName+"/api", os.ModePerm)
	os.Mkdir("./"+sc.ServiceName+"/logic", os.ModePerm)

	outputFile, _ := os.Create("./" + sc.ServiceName + "/service.go")
	defer outputFile.Close()
	err := sc.serviceTmpl.Execute(outputFile, sc)
	if err != nil {
		fmt.Println("execute template error", err)
		return
	}
	fmt.Println("create service file success")
	fmt.Println("service name:", sc.ServiceName)

	apiFile, _ := os.Create("./" + sc.ServiceName + "/api/entry.go")
	defer apiFile.Close()
	err = sc.apiTmpl.Execute(apiFile, sc)
	if err != nil {
		fmt.Println("execute template error", err)
		return
	}
	fmt.Println("create api file success")
	fmt.Println("api name:", sc.ServiceName)
	fmt.Println("api path:", "./"+sc.ServiceName+"/api/entry.go")
}
