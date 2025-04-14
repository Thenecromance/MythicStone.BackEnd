package creator

import (
	"MythicStone/v2/global"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/spf13/cobra"
)

const (
	serviceTemplatePath = "../resources/templates/service/service.tmpl"
	apiTemplatePath     = "../resources/templates/service/api/entry.tmpl"
)

var sc ServiceCreator
var ServiceCommand = &cobra.Command{
	Use:   "service",
	Short: "create a new service for MythicStone v2",
	Long:  `create a new service for MythicStone v2`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := sc.LoadTemplates(); err != nil {
			fmt.Println("Error loading templates:", err)
			return
		}
		if err := sc.CreateService(); err != nil {
			fmt.Println("Error creating service:", err)
			return
		}
		fmt.Println("Service created successfully:", sc.ServiceName)
	},
}

func init() {
	ServiceCommand.PersistentFlags().StringVarP(&sc.ServiceName, "name", "n", "", "name of the service")
	ServiceCommand.MarkPersistentFlagRequired("name")

	ServiceCommand.PersistentFlags().StringVarP(&sc.Description, "description", "d", "", "add your service description here")

	global.RootCmd.AddCommand(ServiceCommand)
}

type ServiceCreator struct {
	serviceTmpl *template.Template
	apiTmpl     *template.Template
	ServiceName string
	Description string
}

// LoadTemplates loads the service and API templates from predefined paths
func (s *ServiceCreator) LoadTemplates() error {
	// Load the service template
	serviceAbsPath, err := filepath.Abs(serviceTemplatePath)
	if err != nil {
		return fmt.Errorf("failed to resolve service template path: %w", err)
	}
	serviceBuf, err := os.ReadFile(serviceAbsPath)
	if err != nil {
		return fmt.Errorf("failed to read service template file: %w", err)
	}
	s.serviceTmpl = template.Must(template.New("service").Parse(string(serviceBuf)))

	// Load the API template
	apiAbsPath, err := filepath.Abs(apiTemplatePath)
	if err != nil {
		return fmt.Errorf("failed to resolve API template path: %w", err)
	}
	apiBuf, err := os.ReadFile(apiAbsPath)
	if err != nil {
		return fmt.Errorf("failed to read API template file: %w", err)
	}
	s.apiTmpl = template.Must(template.New("api").Parse(string(apiBuf)))

	return nil
}

// CreateService generates the service and API files based on the loaded templates
func (s *ServiceCreator) CreateService() error {
	// Define the target directories
	serviceDir := filepath.Join(".", s.ServiceName)
	apiDir := filepath.Join(serviceDir, "api")
	logicDir := filepath.Join(serviceDir, "logic")

	// Create the directories
	if err := os.MkdirAll(apiDir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}
	if err := os.MkdirAll(logicDir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create logic directory: %w", err)
	}

	// Create the service file
	serviceFilePath := filepath.Join(serviceDir, "service.go")
	if err := s.createFileFromTemplate(serviceFilePath, s.serviceTmpl); err != nil {
		return fmt.Errorf("failed to create service file: %w", err)
	}
	fmt.Println("Service file created successfully:", serviceFilePath)

	// Create the API file
	apiFilePath := filepath.Join(apiDir, "entry.go")
	if err := s.createFileFromTemplate(apiFilePath, s.apiTmpl); err != nil {
		return fmt.Errorf("failed to create API file: %w", err)
	}
	fmt.Println("API file created successfully:", apiFilePath)

	return nil
}

// createFileFromTemplate creates a file from the given template and writes the content
func (s *ServiceCreator) createFileFromTemplate(filePath string, tmpl *template.Template) error {
	outputFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer outputFile.Close()

	if err := tmpl.Execute(outputFile, s); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}
	return nil
}
