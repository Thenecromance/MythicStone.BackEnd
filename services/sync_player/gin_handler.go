//go:build gin
// +build gin

// Path: ../services/sync_player/gin_handler.go

package sync_playerservice

import "github.com/gin-gonic/gin"

// Add gin Handle function here

func (s *Service) syncPlayerHandler(c *gin.Context) {
	cnt := s.SyncAllPlayers(c)

	c.JSON(200, gin.H{
		"message": "Syncing all players",
		"count":   cnt,
	})
}
