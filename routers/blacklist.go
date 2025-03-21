package routers

import (
	"MythicStone/routers/blacklist"
	"MythicStone/utils/log"
	"github.com/gin-gonic/gin"
	"time"
)

func RegisterBlackListService(root *gin.RouterGroup) {
	log.Info("register black list service routes...")
	start := time.Now()
	defer log.Infof("register black list service took %s", time.Since(start))

	v1 := root.Group("/blacklist")
	setupBlackList(v1)
}

func setupBlackList(root *gin.RouterGroup) {
	//root.GET("/search", blacklist.GetBlackList)
	root.POST("/add", blacklist.AddBlackList)
	root.GET("/list", blacklist.GetBlackList)
	root.DELETE("/", blacklist.RemoveFromBlackList)
}
