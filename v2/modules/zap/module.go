package zapModule

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Module struct {
	logger *zap.Logger
	sugar  *zap.SugaredLogger
}

// Logger returns the underlying zap.Logger instance.
func (m *Module) Logger() *zap.Logger {
	return m.logger
}

// SugaredLogger returns the zap.SugaredLogger instance for structured logging.
func (m *Module) SugaredLogger() *zap.SugaredLogger {
	return m.sugar
}

// shutdown ensures that the logger resources are properly flushed and closed.
func (m *Module) shutdown(ctx context.Context) error {
	m.logger.Sync()
	m.sugar.Sync()
	return nil
}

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

// New creates a new instance of the Module and registers lifecycle hooks.
func New(lc fx.Lifecycle) *Module {
	m := &Module{}
	m.initialize()

	lc.Append(fx.Hook{
		OnStop: m.shutdown,
	})

	return m
}
