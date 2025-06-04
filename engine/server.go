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

func (e *Engine) LoadRouter(route []sys_models.Handlers) {
	e.loadRouterOn(e.router, route)
}

func (e *Engine) LoadApi(route []sys_models.Handlers) {
	e.loadRouterOn(e.api, route)
}

func (e *Engine) loadRouterOn(group gin.IRouter, route []sys_models.Handlers) {
	for _, r := range route {
		switch r.Method {
		case "GET":
			group.GET(r.Path, r.Handler)
		case "POST":
			group.POST(r.Path, r.Handler)
		case "PUT":
			group.PUT(r.Path, r.Handler)
		case "DELETE":
			group.DELETE(r.Path, r.Handler)
		default:
			e.logger.Error("Unsupported method: ", r.Method)
		}
	}
}

func (e *Engine) LoadMiddleWare(mw gin.HandlerFunc) {
	e.router.Use(mw)
}

func Invoker(*Engine) {}
