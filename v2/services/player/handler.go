package playerservice

import "github.com/gin-gonic/gin"

func (s *Service) GetPlayer(ctx *gin.Context) {
	// Implement the logic to get a player
	ctx.JSON(200, gin.H{
		"message": "Get Player",
	})
}

func (s *Service) GetEquipment(ctx *gin.Context) {
	// Implement the logic to get equipment
	ctx.JSON(200, gin.H{
		"message": "Get Equipment",
	})
}


