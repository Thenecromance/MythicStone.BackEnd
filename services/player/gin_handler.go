//go:build gin
// +build gin

package playerservice

import (
	api_response "MythicStone/helper/api_response"

	"github.com/gin-gonic/gin"
)

type Player struct {
	Realm string `uri:"realm" binding:"required"`
	Name  string `uri:"name" binding:"required"`
}

func (s *Service) parseParams(ctx *gin.Context) (string, string) {
	var player Player
	if err := ctx.ShouldBindUri(&player); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid parameters"})
		ctx.Abort()
	}

	return player.Name, player.Realm
}

func (s *Service) GetPlayer(ctx *gin.Context) {
	resp := api_response.
		New(ctx).
		Bind(&{}).
		BindHandler(s,"GetPlayer").
		Build()

	name, realm := s.parseParams(ctx)

	sum := s.Player(ctx, name, realm)


	// Implement the logic to get player information
	/* ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"player":  sum,
	})
	*/

	ctx.JSON(200, gin.H{"message": name + " " + realm})
}

func (s *Service) GetEquipment(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	equip := s.Equipment(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"player":  equip,
	})

}

func (s *Service) GetStatics(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	statics := s.Statics(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"player":  statics,
	})

}
