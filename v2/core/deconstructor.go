package core

//todo: prevent when calling the engine close but service still working

func (e *Engine) closeService() {
	/* for _, service := range e.services {
		if err := service.ShutDown(); err != nil {
			panic(err)
		}
	} */

	//follow the LIFO principle
	for i := len(e.services) - 1; i >= 0; i-- {
		if err := e.services[i].ShutDown(); err != nil {
			panic(err)
		}
	}
}

func (e *Engine) closeModules() {
	/* for _, module := range e.modules {
		if err := module.ShutDown(); err != nil {
			panic(err)
		}
	} */

	//follow the LIFO principle
	for i := len(e.modules) - 1; i >= 0; i-- {
		if err := e.modules[i].ShutDown(); err != nil {
			panic(err)
		}
	}
}

func (e *Engine) close() {

	// close all service before the modules
	// because the service may depend on the modules
	// and the modules should not depend on the service
	// so the service should be closed first
	// and the modules should be closed last
	e.closeService()
	e.closeModules()
}
