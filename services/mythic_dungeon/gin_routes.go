// Path: ../services/mythic_dungeon/gin_routes.go
//+build gin
package mythic_dungeonservice

import (
	"MythicStone/models/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
		/*{
			Method:  "GET",
			Path:    "/path",
			Handler: s.yourApiHandler,
		},*/
	}

	return handlers
}
