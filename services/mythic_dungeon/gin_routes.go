//go:build gin
// +build gin

// Path: ../services/mythic_dungeon/gin_routes.go
package mythic_dungeonservice

import (
	"MythicStone/models/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
		{
			Method:  "GET",
			Path:    "/dungeon/season",
			Handler: s.getSeasonDungeon,
		},
		{
			Method:  "GET",
			Path:    "/dungeon",
			Handler: s.getAllDungeons,
		},
	}

	return handlers
}

func (s *Service) HandlersV2() []*sys_models.Route {
	/*
		Path               string          `json:"path,omitempty"  yaml:"path"`                                // Relative path for the route, e.g., "/users"
		RequiredMiddleWare []string        `json:"required_middle_ware,omitempty" yaml:"required_middle_ware"` // List of middlewares required for this route (e.g., "auth", "logging")
		Method             string          `json:"method,omitempty" yaml:"method"`                             // HTTP method for the route (e.g., "GET", "POST", "PUT", "DELETE")
		Handler            string          `json:"handler,omitempty" yaml:"handler"`                           // Name of the handler function to be called for this route
		HandlerFunc        gin.HandlerFunc `json:"-" yaml:"-"`                                                 // Actual handler function for the route, can be nil if only Handler is set
	*/
	return []*sys_models.Route{
		/*{
			Path:    "/api/dungeon/season",
			Method:  "GET",
			Handler: utils.NameOfFunction(s.getSeasonDungeon),

		},*/
		sys_models.NewRoute("/api/dungeon/season", "GET", s.getSeasonDungeon, "cors", "singleflight"),
		sys_models.NewRoute("/api/dungeon", "GET", s.getAllDungeons, "cors", "singleflight"),
	}
}
