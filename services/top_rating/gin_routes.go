// Path: ../services/top_rating/gin_routes.go
//+build gin
package top_ratingservice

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
