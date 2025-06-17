//go:build gin
// +build gin

package singleflight

import (
	"github.com/gin-gonic/gin"
	"strings"
)

func (*Module) buildKey(ctx *gin.Context) string {
	var key strings.Builder
	key.WriteString(ctx.Request.URL.Path)
	key.WriteString("-")
	key.WriteString(ctx.Request.Method)
	return key.String()
}

func (m *Module) handler(ctx *gin.Context) {

	_, err, _ := m.group.Do(m.buildKey(ctx), func() (interface{}, error) {
		ctx.Next()

		return nil, nil
	})

	if err != nil {
		m.logger.Errorf("Singleflight error: %v", err)
	}
}

func (m *Module) MiddleWare() gin.HandlerFunc {
	return m.handler
}

func (m *Module) Name() string {
	return "singleflight"
}
