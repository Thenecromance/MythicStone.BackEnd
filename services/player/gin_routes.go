//go:build gin

package playerservice

import (
	"MythicStone/models/sys_models"
	"net/http"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{

		{
			Method:  "GET",
			Path:    "/:realm/:name",
			Handler: s.getPlayer,
		},
		/*	{
				Method:  "GET",
				Path:    "/:realm/:name/equipment",
				Handler: s.getEquipment,
			},
			{
				Method:  "GET",
				Path:    "/:realm/:name/static",
				Handler: s.getStatics,
			},*/
		{
			Method:  "GET",
			Path:    "/:realm/:name/dungeons",
			Handler: s.getPlayerBestDungeons,
		}, {
			Method:  "GET",
			Path:    "/:realm/:name/period",
			Handler: s.getPlayerPeriodDungeons,
		},
	}

	return handlers
}

func (s *Service) Routes() []*sys_models.Route {
	routes := []*sys_models.Route{
		sys_models.NewRoute("/api/:realm/:name", http.MethodGet, s.getPlayer, "jwt", "cors"),
		sys_models.NewRoute("/api/:realm/:name/equipment", http.MethodGet, s.getEquipment, "jwt", "cors"),
		sys_models.NewRoute("/api/:realm/:name/static", http.MethodGet, s.getStatics, "jwt", "cors"),
		sys_models.NewRoute("/api/:realm/:name/dungeons", http.MethodGet, s.getPlayerBestDungeons, "jwt", "cors"),
	}
	return routes
}
