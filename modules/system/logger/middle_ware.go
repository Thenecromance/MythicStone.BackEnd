package logger

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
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

func MiddleWare() gin.HandlerFunc {
	if instance == nil {
		instance = &Module{}
		instance.onStart(context.Background())
	}

	return instance.MiddleWare()
}
