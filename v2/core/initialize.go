package core

import "MythicStone/v2/initialize"

func (e *Engine) loadFromInitializor() {

	defer func() {
		initialize.ModuleList = nil  //clean up the module list
		initialize.ServiceList = nil //clean up the service list
	}()
	if e.ignoreInitializor {
		return
	}
	e.modules = append(e.modules, initialize.ModuleList...)
	e.services = append(e.services, initialize.ServiceList...)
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

func (e *Engine) runService() {
	/*
		 	for _, service := range e.services {
				go func() {
					if err := service.Run(); err != nil {
						panic(err)
					}
				}()
			}
	*/
}

func (e *Engine) initializeModules() {
	for _, module := range e.modules {
		if err := module.Initialize(); err != nil {
			panic(err)
		}
	}
}
func (e *Engine) initializeService() {
	for _, service := range e.services {
		if err := service.Initialize(); err != nil {
			panic(err)
		}
	}
}
func (e *Engine) initialize() {
	e.initializeModules()
	e.initializeService()

	e.runModules()
	e.runService()
}
