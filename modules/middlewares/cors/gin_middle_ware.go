//go:build gin
// +build gin

package corsModule

import (
	"MythicStone/models/sys_models"
	"MythicStone/utils"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
)

func (m *Module) handler() gin.HandlerFunc {

	return cors.New(cors.Config{
		AllowOrigins:     m.allowOrigins,
		AllowMethods:     m.allowMethods,
		AllowHeaders:     m.allowHeaders,
		ExposeHeaders:    m.exposeHeaders,
		AllowCredentials: m.allowCredentials,
		MaxAge:           12 * time.Hour,
	})
}

func (m *Module) MiddleWare() *sys_models.MiddleWare {
	return &sys_models.MiddleWare{
		Name:        "cors",
		Handler:     utils.NameOfFunction(m.handler),
		HandlerFunc: m.handler(),
	}
}
