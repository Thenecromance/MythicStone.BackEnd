//go:build gin

package playerservice

import (
	"MythicStone/global"
	"MythicStone/models/model"
	"fmt"
	"github.com/bytedance/sonic"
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

func (s *Service) getPlayer(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	s.logger.Debugf("getPlayer: %s %s", name, realm)

	key := fmt.Sprintf("dto:%s-%s", name, realm)
	var raw string
	_ = s.storage.Get(ctx, key, &raw) // Try to get the raw JSON from cache

	if raw != "" { // if found, return it directly (no copy)
		ctx.Data(200, "application/json", []byte(raw))
		return
	}

	sum := s.Player(ctx, name, realm)
	if sum == nil {
		ctx.JSON(404, gin.H{"error": "Player not found"}) // temp response simply
		return
	}
	buf, _ := sonic.Marshal(sum)
	go func() {
		_ = s.storage.Set(ctx, key, buf, global.UserCacheTime)

	}()

	ctx.JSON(200, sum)
}

func (s *Service) getEquipment(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	equip := s.Equipment(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"equipment": equip,
	})

}

func (s *Service) getStatics(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	statics := s.Statics(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"statics": statics,
	})

}

func (s *Service) getPlayerBestDungeons(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	bestDungeons := s.PlayerBestDungeons(ctx, name, realm)

	dtos := make([]*model.BestDungeonHistoryDTO, 0, len(bestDungeons))
	for _, dungeon := range bestDungeons {
		dtos = append(dtos, s.dungeonHistoryToDTO(ctx, dungeon))
	}

	// Implement the logic to get player information
	ctx.JSON(200, dtos)
}

func (s *Service) getPlayerPeriodDungeons(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)

	periodDungeons := s.PlayerPeriodDungeons(ctx, name, realm)

	dtos := make([]*model.BestDungeonHistoryDTO, 0, len(periodDungeons))
	for _, dungeon := range periodDungeons {
		dtos = append(dtos, s.periodDungeonToDTO(ctx, dungeon))
	}

	// Implement the logic to get player information
	ctx.JSON(200, dtos)
}
