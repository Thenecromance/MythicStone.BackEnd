//go:build gin
// +build gin

package playerservice

import (
	"MythicStone/models/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
	
		{
			Method:  "GET",
			Path:    "/:realm/:name",
			Handler: s.GetPlayer,
		},
		{
			Method:  "GET",
			Path:    "/:realm/:name/equipment",
			Handler: s.GetEquipment,
		},
		{
			Method:  "GET",
			Path:    "/:realm/:name/static",
			Handler: s.GetStatics,
		},
		{
			Method:  "GET",
			Path:    "/:realm/:name/dungeons",
			Handler: s.GetPlayerBestDungeons,
		},
	}

	return handlers
}
