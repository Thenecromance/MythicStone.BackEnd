//go:build gin
// +build gin

package engine

import (
	"MythicStone/Interface"
	"MythicStone/models/sys_models"
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Engine struct {
	middleWareMgr *middleWareMgr
	routerMgr     *routerMgr
	router        *gin.Engine
	api           *gin.RouterGroup
	srv           *http.Server
	logger        Interface.Logger
}

func (e *Engine) Run() {
	e.logger.Info("Starting HTTP server...")
	if err := e.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		e.logger.Error("Failed to start server: ", err)
	}

}
func (e *Engine) onStop(ctx context.Context) error {
	e.logger.Info("Stopping HTTP server...")
	return e.srv.Shutdown(ctx)
}

func (e *Engine) LoadRoute(route []sys_models.Handlers) {
	for _, r := range route {
		switch r.Method {
		case "GET":
			e.api.GET(r.Path, r.Handler)
		case "POST":
			e.api.POST(r.Path, r.Handler)
		case "PUT":
			e.api.PUT(r.Path, r.Handler)
		case "DELETE":
			e.api.DELETE(r.Path, r.Handler)
		default:
			e.logger.Error("Unsupported method: ", r.Method)
		}
	}
}

func (e *Engine) LoadMiddleWare(mw gin.HandlerFunc) {
	e.router.Use(mw)
}
func Invoker(*Engine) {}
