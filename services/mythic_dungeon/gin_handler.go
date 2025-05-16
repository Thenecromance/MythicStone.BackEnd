//go:build gin
// +build gin

// Path: ../services/mythic_dungeon/gin_handler.go
package mythic_dungeonservice

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
)

// Add gin Handle function here

/*func (s *Service) ginHandlerDemo(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello World",
	})
}
*/

func (s *Service) getSeasonDungeon(c *gin.Context) {
	if s.strSeasonCache != "" {
		c.Data(200, "application/json", []byte(s.strSeasonCache))
		return
	}

	dungeons := s.GetSeasonDungeons(c)
	// Return the dungeon data as JSON
	buf, _ := json.Marshal(dungeons)
	s.strSeasonCache = string(buf)
	c.JSON(200, dungeons)
}

func (s *Service) getAllDungeons(c *gin.Context) {
	if s.strAllDungeonCache != "" {
		c.Data(200, "application/json", []byte(s.strSeasonCache))
		return
	}

	dungeons := s.GetAllMythicDungeon(c)
	buf, _ := json.Marshal(dungeons)
	s.strAllDungeonCache = string(buf)
	// Return the dungeon data as JSON
	c.JSON(200, dungeons)

}
