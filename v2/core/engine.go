package core

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/core/schedule"
	"strings"

	"github.com/gin-gonic/gin"
)

type Engine struct {
	gin      *gin.Engine
	schedule *schedule.Schedule

	modules  []Interface.IModule
	services []Interface.IService
}

// Run starts the engine
func (e *Engine) Run() {

	e.schedule.Run()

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

func (e *Engine) AddService(service Interface.IService) {
	//service.Name() = "service." + *service.Name()
	//e.g. service.Name() = "service.player"

	e.services = append(e.services, service)
}

func (e *Engine) GetService(serviceName string) Interface.IService {
	for _, service := range e.services {
		if *service.Name() == serviceName {
			return service
		}
	}
	return nil
}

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

func (e *Engine) Add(object any) {
	switch object.(type) {
	case Interface.IModule:
		e.AddModule(object.(Interface.IModule))
	case Interface.IService:
		e.AddService(object.(Interface.IService))
	default:
		panic("unknown type")
	}
}

func New() *Engine {

	return &Engine{
		gin:      gin.Default(),
		schedule: schedule.New(),
	}
}
