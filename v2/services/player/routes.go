package playerservice

import (
	"MythicStone/v2/models/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
		{
			Method:  "GET",
			Path:    "/v1/api/:realm/:name",
			Handler: s.GetPlayer,
		},
		{
			Method:  "POST",
			Path:    "/v1/api/equipment",
			Handler: s.GetEquipment,
		},
	}

	return handlers
}
