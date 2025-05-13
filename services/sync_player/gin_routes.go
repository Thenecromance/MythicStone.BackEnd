//go:build gin
// +build gin

// Path: ../services/sync_player/gin_routes.go
package sync_playerservice

import (
	"MythicStone/models/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
		{
			Method:  "GET",
			Path:    "/sync",
			Handler: s.syncPlayerHandler,
		},
	}

	return handlers
}
