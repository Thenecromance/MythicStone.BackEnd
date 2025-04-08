// Auto-generated file
package clientservice

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/services/client/api"
)

type Service struct {
	meta Interface.MetaData
}

// Initialize implements Interface.IService.
func (s *Service) Initialize() error {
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
	return s.meta.Name
}

func New() Interface.IService {
	return &Service{
		meta: Interface.MetaData{
			Name: "service.client",
			Desc: "add description here",
		},
	}
}
