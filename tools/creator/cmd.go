//go:build dev
// +build dev

package creator

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/spf13/cobra"
)

// TemplateConfig 模板配置
type TemplateConfig struct {
	PackageName string
	Path        string
	Description string
	Version     string
}

var (
	Command = &cobra.Command{
		Use:   "create",
		Short: "Code generation tool",
		Long:  `Automatically generate service or module base code structure`,
	}

	serviceCmd = &cobra.Command{
		Use:   "service <name>",
		Short: "Create a new service",
		Args:  cobra.ExactArgs(1),
		Run:   createService,
	}

	moduleCmd = &cobra.Command{
		Use:   "module <name>",
		Short: "Create a new module",
		Args:  cobra.ExactArgs(1),
		Run:   createModule,
	}

	// 全局配置
	description string
	version     string
)

func init() {
	// 添加公共flag
	Command.PersistentFlags().StringVarP(&description, "desc", "d", "", "Description of the component")
	Command.PersistentFlags().StringVarP(&version, "version", "v", "1.0.0", "Version of the component")

	// 注册子命令
	Command.AddCommand(serviceCmd)
	Command.AddCommand(moduleCmd)
}

// createService 创建服务
func createService(cmd *cobra.Command, args []string) {
	name := args[0]
	basePath := filepath.Join("services", name)

	// 创建目录结构
	if err := createDir(basePath); err != nil {
		exitWithError(err)
	}

	// 准备模板数据
	data := TemplateConfig{
		PackageName: name,
		Path:        basePath,
		Description: description,
		Version:     version,
	}

	// 生成服务文件
	for filename, tmpl := range FileTemplates {
		if err := generateFile(basePath, filename, tmpl, data); err != nil {
			exitWithError(fmt.Errorf("generate %s failed: %w", filename, err))
		}
	}

	fmt.Printf("Service '%s' created successfully in %s\n", name, basePath)
}

// createModule 创建模块
func createModule(cmd *cobra.Command, args []string) {
	name := args[0]
	basePath := filepath.Join("modules", name)

	// 创建目录结构
	if err := createDir(basePath); err != nil {
		exitWithError(err)
	}

	// 准备模板数据
	data := TemplateConfig{
		PackageName: name,
		Path:        basePath,
		Description: description,
		Version:     version,
	}

	// 生成模块文件
	for filename, tmpl := range ModuleTemplates {
		if err := generateFile(basePath, filename, tmpl, data); err != nil {
			exitWithError(fmt.Errorf("generate %s failed: %w", filename, err))
		}
	}

	fmt.Printf("Module '%s' created successfully in %s\n", name, basePath)
}

// createDir 创建目录
func createDir(path string) error {
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		return fmt.Errorf("directory %s already exists", path)
	}

	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	return nil
}

// generateFile 生成文件
func generateFile(basePath, filename, tmplContent string, data TemplateConfig) error {
	filePath := filepath.Join(basePath, filename)
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	tmpl, err := template.New(filename).Parse(tmplContent)
	if err != nil {
		return err
	}

	if err := tmpl.Execute(file, data); err != nil {
		return err
	}

	return nil
}

// exitWithError 输出错误并退出
func exitWithError(err error) {
	fmt.Printf("Error: %v\n", err)
	os.Exit(1)
}
