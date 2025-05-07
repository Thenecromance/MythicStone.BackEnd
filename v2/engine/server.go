package engine

import (
	"MythicStone/v2/models/sys_models"
	zapModule "MythicStone/v2/modules/system/zap"
	"context"
	"errors"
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
	if err := e.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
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

func (e *Engine) LoadRoute(route []sys_models.Handlers) {
	for _, r := range route {

		switch r.Method {
		case "GET":
			e.router.GET(r.Path, r.Handler)
		case "POST":
			e.router.POST(r.Path, r.Handler)
		case "PUT":
			e.router.PUT(r.Path, r.Handler)
		case "DELETE":
			e.router.DELETE(r.Path, r.Handler)
		default:
			e._logger.Error("Unsupported method: ", r.Method)
		}
	}
}
func Invoker(*Engine) {}
