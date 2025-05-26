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
		New(ctx)
	//todo: bugged here
	name, realm := s.parseParams(ctx)
	s.logger.Infof("GetPlayer: %s %s", name, realm)

	sum := s.Player(ctx, name, realm)

	// Implement the logic to get player information
	/* ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"player":  sum,
	})
	*/
	resp.Content["message"] = name + " " + realm
	resp.Content["player"] = sum
	resp.Success()
}

func (s *Service) GetEquipment(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	equip := s.Equipment(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message":   name + " " + realm,
		"equipment": equip,
	})

}

func (s *Service) GetStatics(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	statics := s.Statics(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"statics": statics,
	})

}

func (s *Service) GetLua(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	s.BuildLuaTable(ctx)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"Done":    "Done",
	})

}
