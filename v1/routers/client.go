package routers

import (
	ImplClient "MythicStone/v1/routers/client"
	"MythicStone/v1/utils/log"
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
	root.POST("/register", ImplClient.Register)
	root.POST("/login", ImplClient.Login)
}
