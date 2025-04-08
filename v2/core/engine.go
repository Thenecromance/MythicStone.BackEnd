package core

import (
	"MythicStone/v2/Interface"
	"strings"

	"github.com/gin-gonic/gin"
)

type Engine struct {
	gin      *gin.Engine
	modules  []Interface.IModule
	services []Interface.IService
}

func (e *Engine) runModules() {
	for _, module := range e.modules {
		go func() {
			if err := module.Run(); err != nil {
				panic(err)
			}
		}()
	}
}

// Run starts the engine
func (e *Engine) Run() {

	e.runModules()

	e.gin.Run()
}

func (e *Engine) AddModule(module Interface.IModule) {
	e.modules = append(e.modules, module)
}

func (e *Engine) GetModule(moduleName string) Interface.IModule {
	for _, module := range e.modules {
		if module.Name() == moduleName {
			return module
		}
	}
	return nil
}

// It will return nil if the service is not found
// The service name should be in the format of "serviceName"
func (e *Engine) AddService(service Interface.IService) {
	e.services = append(e.services, service)
}

// GetService returns a service by name
func (e *Engine) GetService(serviceName string) Interface.IService {
	for _, service := range e.services {
		if service.Name() == serviceName {
			return service
		}
	}
	return nil
}

// Get returns a module or service by name
// The name should be in the format of "module.moduleName" or "service.serviceName"
func (e *Engine) Get(name string) interface{} {
	split := strings.Split(name, ".")
	if len(split) != 2 {
		return nil
	}
	typeName := split[0]
	serviceName := split[1]

	if typeName == "module" {
		return e.GetModule(serviceName)
	}
	if typeName == "service" {
		return e.GetService(serviceName)
	}
	return nil
}

// Add adds a module or service to the engine
// It will panic if the type is unknown
func (e *Engine) Add(objects ...any) {
	for _, object := range objects {
		switch object.(type) {
		case Interface.IModule:
			e.AddModule(object.(Interface.IModule))
		case Interface.IService:
			e.AddService(object.(Interface.IService))
		default:
			panic("unknown type")
		}
	}
}

func New() *Engine {

	return &Engine{
		gin: gin.Default(),
	}
}
