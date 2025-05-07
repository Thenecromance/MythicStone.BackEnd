//go:build gin

package engine

import (
	zapModule "MythicStone/v2/modules/system/zap"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Engine struct {
	router  *gin.Engine
	srv     *http.Server
	_logger *zap.SugaredLogger
}

func (e *Engine) Run() {
	e._logger.Info("Starting HTTP server...")
	if err := e.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		e._logger.Error("Failed to start server: ", err)
	}

}
func (e *Engine) stop(ctx context.Context) error {
	e._logger.Info("Stopping HTTP server...")
	return e.srv.Shutdown(ctx)
}

func New(lc fx.Lifecycle, logger *zapModule.Module) *Engine {
	e := &Engine{
		router: gin.Default(),
		srv: &http.Server{
			Addr: ":8080",
		},
		_logger: logger.SugaredLogger().Named("engine"),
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
		OnStop: e.stop,
	})
	return e
}

func (e *Engine) LoadRoute(route gin.HandlerFunc) {
	e.router.GET("/ping", route)
}
func Invoker(*Engine) {}
