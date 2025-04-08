package playerservice

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/services/player/api"
)

type Service struct {
	name string
}

// API implements Interface.IService.
func (s *Service) API() Interface.APIList {
	return api.List()
}

// Name implements Interface.IService.
func (s *Service) Name() *string {
	return &s.name
}

func New() Interface.IService {
	return &Service{
		name: "service.player",
	}
}
