//go:build gin

package playerservice

import (
	"MythicStone/helper"
	"MythicStone/models/model"
	psm "MythicStone/services/player/model"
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
	state := s.getRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "Player is not allowed to show"})
		return
	}

	key := fmt.Sprintf("dto:%s-%s", name, realm)

	//get from cache first, if it exists, just directly response the json data
	if value, ok := s.playerDTOPool.Get(key); ok {
		cnt.Add(1)
		raw, err := helper.Decompress(value.compressed)
		if err != nil {
			return
		}
		ctx.Data(200, "application/json", raw)

		if isDataValid(value.updatedAt) &&
			s.getRoleState(name, realm) != psm.NotAllowed &&
			s.getRoleState(name, realm) != psm.Updating {
			// check if the data is valid,if it's already larger than 8 hours,then just let the system update it
			// in this case, I can easily implement only when someone requests the player data, then the system will update it
			// do update
			go func() {
				s.setRoleState(name, realm, psm.Updating)
				dto := s.Player(ctx.Copy(), name, realm)
				if dto == nil {
					s.setRoleState(name, realm, psm.NotAllowed)
					return
				}
				buf, _ := sonic.Marshal(dto)
				compressed, _ := helper.Compress(buf)
				s.playerDTOPool.Set(key, CompressedDTO{
					compressed: compressed,
					updatedAt:  time.Now().UnixMilli(),
				}, 0)
				s.setRoleState(name, realm, psm.Normal)
			}()
		}
		return
	}

	state = s.getRoleState(name, realm)

	if state == psm.Updating {
		ctx.JSON(503, gin.H{"error": "Player is updating, please try again later"})
		return
	} else if state == psm.NotAllowed {
		ctx.JSON(403, gin.H{"error": "Player is not allowed to show"})
		return
	} else if state == psm.Normal || state == psm.NotInDB {
		s.setRoleState(name, realm, psm.Updating)     // set the state to updating
		defer s.setRoleState(name, realm, psm.Normal) // reset the state after the request is done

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
				updatedAt:  time.Now().UnixMilli(),
			}, 0)
		}(buf)

		ctx.JSON(200, sum)

	} else {
		ctx.JSON(404, gin.H{"error": "Player not found"})
		return
	}
}

func (s *Service) getEquipment(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	state := s.getRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "Player is not allowed to show"})
		return
	}

	equip := s.Equipment(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"equipment": equip,
	})

}

func (s *Service) getStatics(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	state := s.getRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "Player is not allowed to show"})
		return
	}
	statics := s.Statics(ctx, name, realm)

	// Implement the logic to get player information
	ctx.JSON(200, gin.H{
		"message": name + " " + realm,
		"statics": statics,
	})

}

func (s *Service) getPlayerBestDungeons(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	state := s.getRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "Player is not allowed to show"})
		return
	}

	if raw, ok := s.dungeonDTOPool.Get(fmt.Sprintf("%s-%s", name, realm)); ok {
		rawData, err := helper.Decompress(raw.compressed)
		if err != nil {
			ctx.JSON(500, gin.H{"error": "Failed to decompress data"})
			return
		}
		ctx.Data(200, "application/json", rawData)
		return
	}

	bestDungeons := s.PlayerBestDungeons(ctx, name, realm)

	dtos := make([]*model.BestDungeonHistoryDTO, 0, len(bestDungeons))
	for _, dungeon := range bestDungeons {
		dtos = append(dtos, s.dungeonHistoryToDTO(ctx, dungeon))
	}

	raw, _ := sonic.Marshal(dtos)

	// Implement the logic to get player information
	ctx.Data(200, "application/json", raw)

	state = s.getRoleState(name, realm)
	if state == psm.NotAllowed || state == psm.Normal {
		compressed, _ := helper.Compress(raw)
		s.dungeonDTOPool.SetWithTTL(fmt.Sprintf("%s-%s", name, realm), CompressedDTO{
			compressed: compressed,
			updatedAt:  time.Now().UnixMilli(),
		}, 0, 1*time.Hour)
	}

}

func (s *Service) getPlayerPeriodDungeons(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	state := s.getRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "Player is not allowed to show"})
		return
	}

	if raw, ok := s.periodDTOPool.Get(fmt.Sprintf("%s-%s", name, realm)); ok {
		rawData, err := helper.Decompress(raw.compressed)
		if err != nil {
			ctx.JSON(500, gin.H{"error": "Failed to decompress data"})
			return
		}
		ctx.Data(200, "application/json", rawData)
		return
	}

	periodDungeons := s.PlayerPeriodDungeons(ctx, name, realm)

	dtos := make([]*model.BestDungeonHistoryDTO, 0, len(periodDungeons))
	for _, dungeon := range periodDungeons {
		dtos = append(dtos, s.periodDungeonToDTO(ctx, dungeon))
	}

	raw, _ := sonic.Marshal(dtos)
	// Implement the logic to get player information
	ctx.Data(200, "application/json", raw)

	state = s.getRoleState(name, realm)
	if state == psm.NotAllowed || state == psm.Normal {
		compressed, _ := helper.Compress(raw)
		s.periodDTOPool.SetWithTTL(fmt.Sprintf("%s-%s", name, realm), CompressedDTO{
			compressed: compressed,
			updatedAt:  time.Now().UnixMilli(),
		}, 0, 1*time.Hour)
	}
}
