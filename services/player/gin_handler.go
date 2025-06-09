//go:build gin
// +build gin

package playerservice

import (
	"MythicStone/models/model"
	"github.com/gin-gonic/gin"
	"net/url"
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
	//url decoding

	player.Name, _ = url.QueryUnescape(player.Name)
	player.Realm, _ = url.QueryUnescape(player.Realm)

	return player.Name, player.Realm
}

func (s *Service) GetPlayer(ctx *gin.Context) {
	/*resp := api_response.
	New(ctx)*/
	name, realm := s.parseParams(ctx)

	s.logger.Infof("GetPlayer: %s %s", name, realm)

	sum := s.Player(ctx, name, realm)

	// Implement the logic to get player information
	/* ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"player":  sum,
	})
	*/
	//resp.Content["message"] = name + " " + realm
	/*	resp.Content["player"] = sum
		resp.Success()*/

	ctx.JSON(200, sum)
}

func (s *Service) GetEquipment(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	equip := s.Equipment(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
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

func (s *Service) GetPlayerBestDungeons(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	bestDungeons := s.PlayerBestDungeons(ctx, name, realm)

	dtos := make([]*model.BestDungeonHistoryDTO, 0, len(bestDungeons))
	for _, dungeon := range bestDungeons {
		dtos = append(dtos, s.dungeonHistoryToDTO(ctx, dungeon))
	}

	// Implement the logic to get player information
	ctx.JSON(200, dtos)
}
