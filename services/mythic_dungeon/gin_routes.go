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
