package apicontrolModule

import (
	"MythicStone/v1/core"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

type Module struct {
	api *gin.RouterGroup
}

func (m *Module) RegisterRoutesToApi() {} // api data

func (m *Module) RegisterRoutesToClient() {} // client control

func (m *Module) MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
	}
}

func New(lc fx.Lifecycle, c *core.Core) *Module {

	m := &Module{
		api: c.GetEngine().Group("v1/api"),
	}
	return m
}
