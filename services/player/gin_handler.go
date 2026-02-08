//go:build gin

package playerservice

import (
	"MythicStone/enum"
	"MythicStone/helper"
	"MythicStone/models/model"
	psm "MythicStone/services/player/model"
	"fmt"
	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin"
	"net/url"
	"sync"
	"time"
)

type PlayerParams struct {
	Realm string `uri:"realm" binding:"required"`
	Name  string `uri:"name" binding:"required"`
}

func (s *Service) parseParams(ctx *gin.Context) (string, string) {
	var player PlayerParams

	if err := ctx.ShouldBindUri(&player); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid parameters"})
		ctx.Abort()
		return "", ""
	}
	//url decoding

	player.Name, _ = url.QueryUnescape(player.Name)
	player.Realm, _ = url.QueryUnescape(player.Realm)
	return player.Name, s.converter.ServerNameToSlug(player.Realm)
}

func isDataInvalid(UpdateAt int64) bool {
	// 将毫秒时间戳转为 time.Time
	t := time.UnixMilli(UpdateAt)
	// 计算当前时间与目标时间的差值
	return time.Since(t) > 8*time.Hour
}

// 添加一个锁管理器，用于管理每个用户的锁
var playerUpdateLocks sync.Map

//var summaryGroup singleflight.Group

func (s *Service) getPlayer(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return
	}

	state := s.stm.GetRoleState(name, realm)
	s.stm.DebugState(name, state)
	if state == psm.NotAllowed || state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "PlayerParams is not allowed to show"})
		return
	}

	key := fmt.Sprintf("%s-%s", name, realm)

	// 从缓存中获取数据
	s.playerDTOPool.Wait()
	if value, ok := s.playerDTOPool.Get(key); ok {
		raw, err := helper.Decompress(value.compressed)
		if err != nil {
			return
		}

		go func() {
			_, err, _ := s.summaryGroup.Do(key, func() (any, error) {
				if state == enum.StateUpdating {
					return nil, nil
				}
				if isDataInvalid(value.updatedAt) || state == enum.StateNeedToUpdate {
					s.stm.SetRoleState(name, realm, enum.StateUpdating)
					dto := s.Player(ctx.Copy(), name, realm)

					buf, _ := sonic.Marshal(dto)
					compressed, _ := helper.Compress(buf)
					s.playerDTOPool.Set(key, CompressedDTO{
						compressed: compressed,
						updatedAt:  time.Now().UnixMilli(),
					}, 0)
					s.stm.SetRoleState(name, realm, enum.StateReady)
				}
				return nil, nil
			})
			if err != nil {

			}
		}()

		ctx.Data(200, "application/json", raw)
		return
	}

	// 如果缓存中没有数据，执行正常逻辑
	lock, _ := playerUpdateLocks.LoadOrStore(key, &sync.Mutex{})
	mutex := lock.(*sync.Mutex)

	mutex.Lock() // 获取锁
	defer mutex.Unlock()

	// 再次检查缓存，避免重复更新
	s.playerDTOPool.Wait()
	if value, ok := s.playerDTOPool.Get(key); ok {
		raw, err := helper.Decompress(value.compressed)
		if err != nil {
			return
		}
		ctx.Data(200, "application/json", raw)
		return
	}

	sum := s.Player(ctx, name, realm)
	if sum == nil {
		ctx.JSON(404, gin.H{"error": "PlayerParams not found"})
		return
	}

	buf, _ := sonic.Marshal(sum)

	ctx.Data(200, "application/json", buf)

	compressed, _ := helper.Compress(buf)
	s.playerDTOPool.Wait()
	s.playerDTOPool.Set(key, CompressedDTO{
		compressed: compressed,
		updatedAt:  time.Now().UnixMilli(),
	}, 0)
	s.stm.SetRoleState(name, realm, enum.StateReady)
}

func (s *Service) getEquipment(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	state := s.stm.GetRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "PlayerParams is not allowed to show"})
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
	state := s.stm.GetRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "PlayerParams is not allowed to show"})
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
	s.stm.WaitForUpdating(name, realm) // 阻塞直到状态更新完成
	state := s.stm.GetRoleState(name, realm)
	if state != enum.StateReady { // 显式检查状态
		ctx.JSON(500, gin.H{"error": "PlayerParams data is not ready"})
		return
	}

	key := fmt.Sprintf("%s-%s", name, realm)
	if raw, ok := s.dungeonDTOPool.Get(key); ok {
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

	state = s.stm.GetRoleState(name, realm)
	if state == psm.NotAllowed || state == psm.Normal {
		compressed, _ := helper.Compress(raw)
		s.dungeonDTOPool.SetWithTTL(key, CompressedDTO{
			compressed: compressed,
			updatedAt:  time.Now().UnixMilli(),
		}, 0, 1*time.Hour)
	}
}

func (s *Service) getPlayerPeriodDungeons(ctx *gin.Context) {
	name, realm := s.parseParams(ctx)
	s.stm.WaitForUpdating(name, realm) // wait for the player to be updated
	state := s.stm.GetRoleState(name, realm)
	if state == psm.NotAllowed ||
		state == psm.NotExists {
		ctx.JSON(403, gin.H{"error": "PlayerParams is not allowed to show"})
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

	state = s.stm.GetRoleState(name, realm)
	if state == psm.NotAllowed || state == psm.Normal {
		compressed, _ := helper.Compress(raw)
		s.periodDTOPool.SetWithTTL(fmt.Sprintf("%s-%s", name, realm), CompressedDTO{
			compressed: compressed,
			updatedAt:  time.Now().UnixMilli(),
		}, 0, 1*time.Hour)
	}
}
