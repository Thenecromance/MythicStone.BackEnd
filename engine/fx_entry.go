//go:build fx
// +build fx

package engine

import (
	"MythicStone/modules/system/logger"
	"context"
	"github.com/gin-contrib/cors"
	"net/http"
	"time"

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
	//e.router.Use(cors.Default())
	e.router.Use(
		cors.New(cors.Config{
			AllowOrigins:     []string{"https://www.mythicstone.plus"},
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type"},
			ExposeHeaders:    []string{"Content-Length"},
			AllowCredentials: true,
			MaxAge:           12 * time.Hour,
		}))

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
