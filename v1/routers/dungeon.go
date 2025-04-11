package routers

import (
	"MythicStone/v1/routers/dungeon"
	"MythicStone/v1/utils/log"
	"github.com/gin-gonic/gin"
	"time"
)

func RegisterDungeonService(root *gin.RouterGroup) {
	log.Info("register dungeonService service routes...")
	start := time.Now()
	defer log.Infof("register dungeonService service took %s", time.Since(start))

	v1 := root.Group("/dungeon")
	setupDungeon(v1)
}

func setupDungeon(root *gin.RouterGroup) {
	root.GET("/list", Impldungeon.GetDungeonList)

}
