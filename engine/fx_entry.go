//go:build fx
// +build fx

package engine

import (
	zapModule "MythicStone/modules/system/zap"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *Engine {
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
