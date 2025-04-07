package playerservice

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/services/player/api"
)

type Serivce struct {
}

// API implements Interface.IService.
func (s *Serivce) API() Interface.APIList {
	return api.List()
}

// Name implements Interface.IService.
func (s *Serivce) Name() string {
	return "PlayerService"
}

func New() Interface.IService {
	return &Serivce{}
}
