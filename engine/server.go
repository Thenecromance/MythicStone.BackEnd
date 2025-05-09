package engine

import (
	"MythicStone/models/sys_models"
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Engine struct {
	middleWareMgr *middleWareMgr
	routerMgr     *routerMgr
	router        *gin.Engine
	srv           *http.Server
	_logger       *zap.SugaredLogger
}

func (e *Engine) Run() {
	e._logger.Info("Starting HTTP server...")
	if err := e.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		e._logger.Error("Failed to start server: ", err)
	}

}
func (e *Engine) onStop(ctx context.Context) error {
	e._logger.Info("Stopping HTTP server...")
	return e.srv.Shutdown(ctx)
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
