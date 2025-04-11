package routers

import (
	"MythicStone/v1/utils/log"
	"github.com/gin-gonic/gin"
	"time"
)

func RegisterSimcService(root *gin.RouterGroup) {
	log.Info("register SimcService service routes...")
	start := time.Now()
	defer log.Infof("register SimcService service took %s", time.Since(start))

	v1 := root.Group("/simc")
	setupSimc(v1)
}

func setupSimc(root *gin.RouterGroup) {
	//root.GET("/info", Implplayer.PlayerBaseInfo)
	//root.GET("/best", Implplayer.PlayerBestScore)
	//root.GET("/period", Implplayer.PlayerThisWeekBestScore)
	//root.GET("/op", Implplayer.PlayerOpScore)
	//root.GET("/op/detail", Implplayer.PlayerOpScoreDetail)

}
