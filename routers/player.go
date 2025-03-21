package routers

import (
	Implplayer "MythicStone/routers/player"
	"MythicStone/utils/log"
	"github.com/gin-gonic/gin"
	"time"
)

func RegisterPlayerService(root *gin.RouterGroup) {
	log.Info("register playerService service routes...")
	start := time.Now()
	defer log.Infof("register playerService service took %s", time.Since(start))

	v1 := root.Group("/player")
	setupPlayer(v1)
}

func setupPlayer(root *gin.RouterGroup) {
	root.GET("/detail", Implplayer.PlayerDetails)
	root.GET("/equip", Implplayer.PlayerEquipment)
	root.GET("/specialization", Implplayer.PlayerSpecialization)
	root.GET("/info", Implplayer.PlayerBaseInfo)
	root.GET("/best", Implplayer.PlayerBestScore)
	root.GET("/dungeon", Implplayer.PlayerDungeonRating)
	root.GET("/period", Implplayer.PlayerPeriodRating)
	root.GET("/op", Implplayer.PlayerOpScore)
	root.GET("/op/detail", Implplayer.PlayerOpScoreDetail)
}
