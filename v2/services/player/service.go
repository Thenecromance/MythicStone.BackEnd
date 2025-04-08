package playerservice

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/services/player/api"
)

type Service struct {
	Interface.MetaData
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
	return s.MetaData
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
			Name: "PlayerService",
		},
	}
}
