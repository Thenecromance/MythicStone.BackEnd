package routers

import (
	Implimgs "MythicStone/v1/routers/imgs"
	"MythicStone/v1/utils/log"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterImageService(root *gin.RouterGroup) {
	log.Info("register Image service routes...")
	start := time.Now()
	defer log.Infof("register Image service took %s", time.Since(start))

	setupImages(root)
}

func setupImages(root *gin.RouterGroup) {
	root.GET("/avatar", Implimgs.ReqeustImage)

}
