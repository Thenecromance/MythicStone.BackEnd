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
		sys_models.NewRoute("/api/:realm/:name", http.MethodGet, s.getPlayer, "cors", "singleflight"),
		sys_models.NewRoute("/api/:realm/:name/equipment", http.MethodGet, s.getEquipment, "cors", "singleflight"),
		sys_models.NewRoute("/api/:realm/:name/static", http.MethodGet, s.getStatics, "cors", "singleflight"),
		sys_models.NewRoute("/api/:realm/:name/dungeons", http.MethodGet, s.getPlayerBestDungeons, "cors", "singleflight"),
		sys_models.NewRoute("/api/:realm/:name/period", http.MethodGet, s.getPlayerPeriodDungeons, "cors", "singleflight"),
	}
	return routes
}
