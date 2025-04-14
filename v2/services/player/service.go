package playerservice

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/global"
	"MythicStone/v2/initialize"
	"MythicStone/v2/services/player/api"
)

func init() {
	//auto register module to the system
	initialize.ServiceList = append(initialize.ServiceList, New())
}

type Service struct {
	meta Interface.MetaData // all module's meta data will be stored here
	// add your module specific fields here

}

// requestDependencies will request all of the dependencies for this module
// do not edit this function
func (s *Service) requestDependencies() {
	// add your module specific dependencies here

	// if the RequestedModule is nil, then don't need to do anything
	if s.meta.RequestedModule == nil {
		return
	}

	// initialize the dependices map
	s.meta.Dependencies = make(map[string]Interface.IModule)

	for _, moduleName := range s.meta.RequestedModule {
		ptr := global.GetModule(moduleName) // request the module from the engine then store all of the ptr in the map
		if ptr == nil {
			continue
		}
		s.meta.Dependencies[moduleName] = ptr
	}

}

// Initialize implements Interface.IService.
func (s *Service) Initialize() error {
	s.requestDependencies()

	return nil
}

// ShutDown implements Interface.IService.
func (s *Service) ShutDown() error {
	return nil
}

// Meta implements Interface.IService.
func (s *Service) Meta() Interface.MetaData {
	return s.meta
}

// API implements Interface.IService.
func (s *Service) API() Interface.APIList {
	return api.List()
}

// Name implements Interface.IService.
func (s *Service) Name() string {
	return s.Meta().Name
}

func New() Interface.IService {
	return &Service{
		Interface.MetaData{
			Name:            "service.player",
			Desc:            "Player Service",
			RequestedModule: nil, // add your module dependencies here don't need to add "module." prefix
			// for example: []string{"ratedClient", "grom"}
		},
	}
}

//---------------------------- module's specific function ----------------------------//
// add your module specific function here
