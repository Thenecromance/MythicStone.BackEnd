package engine

import (
	zapModule "MythicStone/modules/system/zap"
	"context"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"net/http"
)

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *Engine {
	e := &Engine{
		router: gin.Default(),
		srv: &http.Server{
			Addr: ":8080",
		},
		_logger: logger.SugaredLogger().Named("engine"),
		middleWareMgr: &middleWareMgr{
			logger: logger.SugaredLogger().Named("middle ware manager"),
		},
		routerMgr: &routerMgr{
			logger: logger.SugaredLogger().Named("router manager"),
		},
	}
	e.srv.Handler = e.router

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			e._logger.Info("initialize gin...")
			e.router.Use(logger.MiddleWare())
			e.router.Use(gin.Recovery())

			go e.Run()
			return nil
		},
		OnStop: e.onStop,
	})
	return e
}
