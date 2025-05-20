//go:build gin
// +build gin

package corsModule

import "github.com/gin-gonic/gin"

func (m *Module) MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", m.allowOrigin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", m.allowCredentials)
		c.Writer.Header().Set("Access-Control-Allow-Headers", m.allowHeaders)
		c.Writer.Header().Set("Access-Control-Allow-Methods", m.allowMethods)
		c.Writer.Header().Set("Access-Control-Expose-Headers", m.exposeHeaders)
		c.Writer.Header().Set("Access-Control-Max-Age", m.maxAge)

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
