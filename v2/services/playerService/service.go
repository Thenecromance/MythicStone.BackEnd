package playerservice

import "MythicStone/v2/Interface"

type Serivce struct {
}

// API implements Interface.IService.
func (s *Serivce) API() Interface.APIList {

	panic("unimplemented")
}

// Name implements Interface.IService.
func (s *Serivce) Name() string {
	panic("unimplemented")
}

func New() Interface.IService {
	return &Serivce{}
}
