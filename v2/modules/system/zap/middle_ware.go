//go:build gin || dev

package zapModule

import (
	"github.com/gin-gonic/gin"
	"time"
)

func (m *Module) MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()

		c.Next()

		// 请求后
		latency := time.Since(t)
		// 获取发送的 status
		status := c.Writer.Status()

		m.sugar.Infof("[%s][%s][%d]cost %s", c.Request.URL.Path, c.Request.Method, status, latency)
	}
}
