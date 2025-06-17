//go:build gin
// +build gin

package corsModule

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
)

func (m *Module) MiddleWare() gin.HandlerFunc {

	return cors.New(cors.Config{
		AllowOrigins:     m.allowOrigins,
		AllowMethods:     m.allowMethods,
		AllowHeaders:     m.allowHeaders,
		ExposeHeaders:    m.exposeHeaders,
		AllowCredentials: m.allowCredentials,
		MaxAge:           12 * time.Hour,
	})
}
