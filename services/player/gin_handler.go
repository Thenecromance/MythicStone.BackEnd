package playerservice

import "github.com/gin-gonic/gin"

type Player struct {
	Realm string `uri:"realm" binding:"required"`
	Name  string `uri:"name" binding:"required"`
}

func (s *Service) GetPlayer(ctx *gin.Context) {
	var player Player
	if err := ctx.ShouldBindUri(&player); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid parameters"})
		return
	}

	sum := s.Player(ctx, player.Name, player.Realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": player.Name + " " + player.Realm,
		"player":  sum,
	})

}

func (s *Service) GetEquipment(ctx *gin.Context) {
	var player Player
	if err := ctx.ShouldBindUri(&player); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid parameters"})
		return
	}

	equip := s.Equipment(ctx, player.Name, player.Realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": player.Name + " " + player.Realm,
		"player":  equip,
	})

}

func (s *Service) GetStatics(ctx *gin.Context) {
	var player Player
	if err := ctx.ShouldBindUri(&player); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid parameters"})
		return
	}

	statics := s.Statics(ctx, player.Name, player.Realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": player.Name + " " + player.Realm,
		"player":  statics,
	})

}
