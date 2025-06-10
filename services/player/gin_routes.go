//go:build gin
// +build gin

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

func (s *Service) Routes() []*sys_models.Route {
	routes := []*sys_models.Route{
		sys_models.NewRoute("/:realm/:name", http.MethodGet, s.GetPlayer, "jwt", "cors"),
		sys_models.NewRoute("/:realm/:name/equipment", http.MethodGet, s.GetEquipment, "jwt", "cors"),
		sys_models.NewRoute("/:realm/:name/static", http.MethodGet, s.GetStatics, "jwt", "cors"),
		sys_models.NewRoute("/:realm/:name/dungeons", http.MethodGet, s.GetPlayerBestDungeons, "jwt", "cors"),
	}
	return routes
}
