//go:build legacy_engine && fx
// +build legacy_engine,fx

package engine

import (
	"MythicStone/modules/system/logger"
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/fx"
	"go.uber.org/ratelimit"
)

func MaxAllowed(n int) gin.HandlerFunc {
	sem := make(chan struct{}, n)
	acquire := func() { sem <- struct{}{} }
	release := func() { <-sem }
	return func(c *gin.Context) {
		acquire()       // before request
		defer release() // after request
		c.Next()

	}
}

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

	//e.router.Use(MaxAllowed(20)) // temp add IP block middlewares
	e.rate_limit = ratelimit.New(1000)
	e.api = e.router.Group("/api")
	e.api.Use(
		cors.New(cors.Config{
			AllowOrigins:     []string{viper.GetString("cors.allow_origin")},
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type"},
			ExposeHeaders:    []string{"Content-Length"},
			AllowCredentials: true,
			MaxAge:           12 * time.Hour,
		}))

	e.api.Use(func(c *gin.Context) {
		e.rate_limit.Take() // rate limit
		c.Next()
		if c.Writer.Status() == http.StatusTooManyRequests {
			e.logger.Warnf("Rate limit exceeded for IP: %s", c.ClientIP())
		}
	})
	e.srv.Handler = e.router

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			e.logger.Info("initialize gin...")
			e.logger.Info(viper.GetString("cors.allow_origin"))
			e.router.Use(logger.MiddleWare())
			e.router.Use(gin.Recovery())
			e.router.Use(
				cors.New(cors.Config{
					AllowOrigins:     []string{viper.GetString("cors.allow_origin")},
					AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
					AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type"},
					ExposeHeaders:    []string{"Content-Length"},
					AllowCredentials: true,
					MaxAge:           12 * time.Hour,
				}))

			go e.Run()
			return nil
		},
		OnStop: e.onStop,
	})
	return e
}
