package routers

import (
	ImplClient "MythicStone/routers/client"
	"MythicStone/utils/log"
	"github.com/gin-gonic/gin"
	"time"
)

func RegisterClientService(root *gin.RouterGroup) {
	log.Info("register ClientService service routes...")
	start := time.Now()
	defer log.Infof("register ClientService service took %s", time.Since(start))

	setupClient(root)
}

func setupClient(root *gin.RouterGroup) {
	root.POST("/login", ImplClient.Login)
	//root.GET("/info", Implplayer.PlayerBaseInfo)
	//root.GET("/best", Implplayer.PlayerBestScore)
	//root.GET("/period", Implplayer.PlayerThisWeekBestScore)
	//root.GET("/op", Implplayer.PlayerOpScore)
	//root.GET("/op/detail", Implplayer.PlayerOpScoreDetail)

}
