//go:build gin
// +build gin

// Path: ../services/period/gin_handler.go
package periodservice

import "github.com/gin-gonic/gin"

// Add gin Handle function here

func (s *Service) getPeriod(ctx *gin.Context) {
	// Implement the logic to get period information

	ctx.JSON(200, gin.H{
		"message": "Get Period",
		"period":  s.Period(),
	})
}
