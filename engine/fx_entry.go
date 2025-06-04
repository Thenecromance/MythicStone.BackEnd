//go:build fx
// +build fx

package engine

import (
	"MythicStone/modules/system/logger"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle) *Engine {
	e := &Engine{
		router: gin.Default(),
		srv: &http.Server{
			Addr: ":8080",
		},
		logger: logger.GetLoggerByName("engine"),
		middleWareMgr: &middleWareMgr{
			logger: logger.GetLoggerByName("middle ware manager"),
		},
		routerMgr: &routerMgr{
			logger: logger.GetLoggerByName("router manager"),
		},
	}
	e.api = e.router.Group("/api")
	e.srv.Handler = e.router

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			e.logger.Info("initialize gin...")
			e.router.Use(logger.MiddleWare())
			e.router.Use(gin.Recovery())

			go e.Run()
			return nil
		},
		OnStop: e.onStop,
	})
	return e
}
