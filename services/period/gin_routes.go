//go:build gin
// +build gin

// Path: ../services/period/gin_routes.go
package periodservice

import (
	"MythicStone/models/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
		{
			Method:  "GET",
			Path:    "/period",
			Handler: s.getPeriod,
		},
	}

	return handlers
}

func (s *Service) HandlersV2() []*sys_models.Route {
	return []*sys_models.Route{
		sys_models.NewRoute("/api/period", "GET", s.getPeriod, "cors", "singleflight"),
	}
}
