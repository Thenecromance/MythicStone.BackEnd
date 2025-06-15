//go:build gin

package playerservice

import (
	"MythicStone/helper"
	"MythicStone/models/model"
	"fmt"
	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin"
	"net/url"
	"sync/atomic"
	"time"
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

func isDataValid(UpdateAt int64) bool {
	// 将毫秒时间戳转为 time.Time
	t := time.UnixMilli(UpdateAt)
	// 计算当前时间与目标时间的差值
	return time.Since(t) > 8*time.Hour
}

var cnt atomic.Int64
var total atomic.Int64

func (s *Service) getPlayer(ctx *gin.Context) {
	total.Add(1)
	name, realm := s.parseParams(ctx)
	s.logger.Debugf("getPlayer: %s %s", name, realm)

	key := fmt.Sprintf("dto:%s-%s", name, realm)
	if value, ok := s.playerDTOPool.Get(key); ok {
		cnt.Add(1)
		raw, err := helper.Decompress(value.compressed)
		if err != nil {
			return
		}
		ctx.Data(200, "application/json", raw)

		if isDataValid(value.UpdatedAt) {
			// do update
		}
		return
	}

	sum := s.Player(ctx, name, realm)
	if sum == nil {
		ctx.JSON(404, gin.H{"error": "Player not found"}) // temp response simply
		return
	}

	buf, _ := sonic.Marshal(sum)
	go func(buf []byte) {
		compressed, _ := helper.Compress(buf)
		s.playerDTOPool.Set(key, CompressedDTO{
			compressed: compressed,
			UpdatedAt:  time.Now().UnixMilli(),
		}, 0)
	}(buf)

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
