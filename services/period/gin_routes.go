// Path: ../services/period/gin_routes.go
package periodservice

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
