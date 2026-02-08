//go:build gin
// +build gin

// Path: ../services/mythic_dungeon/gin_handler.go
package mythic_dungeonservice

import (
	"MythicStone/models/model"
	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin"
)

// Add gin Handle function here

func dungeonListToDtoList(dungeons ...*model.DungeonData) []*model.DungeonDTO {

	dtos := make([]*model.DungeonDTO, 0, len(dungeons))
	for _, dungeon := range dungeons {
		dtos = append(dtos, dungeon.ToDTO())
	}
	return dtos
}

type Player struct {
	Realm string `uri:"realm" binding:"required"`
	Name  string `uri:"name" binding:"required"`
}

func parseParams(ctx *gin.Context) (string, string) {
	var player Player
	if err := ctx.ShouldBindUri(&player); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid parameters"})
		ctx.Abort()
	}

	return player.Name, player.Realm
}

func (s *Service) getSeasonDungeon(c *gin.Context) {
	s.seasonCacheLock.RLock()
	if s.strSeasonCache != "" {
		cache := s.strSeasonCache
		s.seasonCacheLock.RUnlock()
		c.Data(200, "application/json", []byte(cache))
		return
	}
	s.seasonCacheLock.RUnlock()

	dungeons := s.SeasonDungeons(c)
	dtos := dungeonListToDtoList(dungeons...)

	{
		buf, _ := sonic.Marshal(dtos)
		s.seasonCacheLock.Lock()
		s.strSeasonCache = string(buf)
		s.seasonCacheLock.Unlock()

		c.JSON(200, dungeons)
	}
}

func (s *Service) getAllDungeons(c *gin.Context) {
	{
		s.allDungeonCacheLock.RLock()
		if s.strAllDungeonCache != "" && s.strAllDungeonCache != "[]" {
			c.Data(200, "application/json", []byte(s.strAllDungeonCache))
			return
		}
		s.allDungeonCacheLock.RUnlock()
	}

	dungeons := s.AllMythicDungeon(c)
	dtos := dungeonListToDtoList(dungeons...)

	{
		s.allDungeonCacheLock.Lock()
		buf, _ := sonic.Marshal(dtos)
		s.strAllDungeonCache = string(buf)
		s.allDungeonCacheLock.Unlock()
		// Return the dungeon data as JSON
		c.Data(200, "application/json", []byte(s.strAllDungeonCache))
	}
}
