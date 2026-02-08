//go:build gin
// +build gin

package singleflight

import (
	"MythicStone/models/sys_models"
	"MythicStone/utils"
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

func (m *Module) MiddleWare() *sys_models.MiddleWare {
	/*
		type MiddleWare struct {
			Name        string          `json:"name,omitempty" yaml:"name"`
			Handler     string          `json:"handler,omitempty" yaml:"handler"`
			HandlerFunc gin.HandlerFunc `json:"-" yaml:"-"` // Handler function for the middlewares
		}

	*/
	return &sys_models.MiddleWare{
		Name:        "singleflight",
		Handler:     utils.NameOfFunction(m.handler),
		HandlerFunc: m.handler,
	}
}

func (m *Module) Name() string {
	return "singleflight"
}
