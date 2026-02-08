//go:build fx && gin
// +build fx,gin

// Package engine implements engine
package engine

import (
	"MythicStone/Interface"
	"MythicStone/models/sys_models"
	"MythicStone/modules/system/logger"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const ModuleVersion = "0.1.0"

// Module Engine Module
type Module struct {
	logger        Interface.Logger
	middleWareMgr Interface.MiddleWareManager
	routeMgr      Interface.RouteManager

	// ---------------
	gin    *gin.Engine
	server *http.Server
}

// RegisterMiddleWares registers one or more middlewares to the middlewares manager.
// Returns an error if registration fails or the manager is not initialized.
//
// Params:
//   - middlewares: list of middlewares pointers to register.
func (m *Module) RegisterMiddleWares(middlewares ...*sys_models.MiddleWare) error {
	if m.middleWareMgr == nil {
		m.logger.Error("MiddleWareManager is not initialized")
		return errors.New("MiddleWareManager is not initialized")
	}
	for _, mw := range middlewares {
		if mw.HandlerFunc == nil {
			m.logger.Error("Middleware handler function is nil for:", mw.Name)
			return errors.New("middlewares handler function is nil")
		}
		if err := m.middleWareMgr.Register(mw); err != nil {
			m.logger.Error("Failed to register middlewares:", mw.Name, "Error:", err)
			return err
		}

	}
	return nil
}

// getRequiredMiddleWares retrieves the handler functions for the specified middlewares names.
// Returns a slice of gin.HandlerFunc.
//
// Params:
//   - mw: list of middlewares names.
func (m *Module) getRequiredMiddleWares(mw ...string) (mwList []gin.HandlerFunc) {
	mwList = make([]gin.HandlerFunc, 0, len(mw))
	for _, name := range mw {
		if tar, err := m.middleWareMgr.Get(name); err == nil && tar != nil {
			mwList = append(mwList, tar.HandlerFunc)
		} else {
			m.logger.Error("Middleware not found or error getting middlewares:", name, " Error:", err)
			return nil
		}
	}
	return mwList
}

// RegisterRoutes registers one or more routes to the gin engine.
// Returns an error if registration fails.
//
// Params:
//   - routes: list of route pointers to register.
func (m *Module) RegisterRoutes(routes ...*sys_models.Route) error {
	for _, route := range routes {
		m.logger.Debugf("%s required middlewares: %v", route.Path, route.RequiredMiddleWare)
		result := m.getRequiredMiddleWares(route.RequiredMiddleWare...)
		result = append(result, route.HandlerFunc)
		m.gin.Handle(
			route.Method,
			route.Path,
			result...,
		)
	}
	return nil
}

// RegisterRouteToGroup registers one or more routes to a specific route group.
// Returns an error if registration fails.
//
// Params:
//   - group: the route group path.
//   - route: list of routes to register.
func (m *Module) RegisterRouteToGroup(group string, route ...*sys_models.Route) error {
	g := m.gin.Group(group)
	for _, r := range route {
		if r.HandlerFunc == nil {
			m.logger.Error("Route handler function is nil for:", r.Path)
			continue
		}
		m.logger.Debugf("%s required middlewares: %v", r.Path, r.RequiredMiddleWare)
		result := m.getRequiredMiddleWares(r.RequiredMiddleWare...)
		result = append(result, r.HandlerFunc)

		g.Handle(r.Method, r.Path, r.HandlerFunc)
	}
	return nil
}

// Run starts the HTTP server and listens for incoming requests.
// Returns an error if the server fails to start.
func (m *Module) Run() error {
	m.logger.Info("Starting HTTP server...")
	if err := m.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		m.logger.Error("Failed to start server: ", err)
	}
	return nil
}

// GetMiddleWareManager returns the middlewares manager instance.
func (m *Module) GetMiddleWareManager() Interface.MiddleWareManager {
	return m.middleWareMgr
}

// GetRouteManager returns the route manager instance.
func (m *Module) GetRouteManager() Interface.RouteManager {
	return m.routeMgr
}

// New creates and initializes a new Engine Module instance.
//
// Params:
//   - middleWareMgr: the middlewares manager instance.
//
// Returns a pointer to the new Module.
func New(
	middleWareMgr Interface.MiddleWareManager,
	// routeMgr Interface.RouteManager,
) *Module {

	m := &Module{
		logger:        logger.GetLoggerByName("engine"),
		middleWareMgr: middleWareMgr,
		//routeMgr:       routeMgr,
		gin: gin.Default(),
		server: &http.Server{
			Addr:                         ":8080", // 默认端口，可以根据需要修改
			DisableGeneralOptionsHandler: false,
			ReadTimeout:                  5 * time.Second,
			WriteTimeout:                 10 * time.Second,
			IdleTimeout:                  120 * time.Second,
			MaxHeaderBytes:               1 << 19, // 512 KB
		},
	}
	m.server.Handler = m.gin
	return m
}

// Start starts the module (asynchronously starts the HTTP server).
// Returns an error if startup fails.
//
// Params:
//   - ctx: context for controlling startup.
func (m *Module) Start(ctx context.Context) error {
	m.logger.Info("Starting Engine module... Version:", ModuleVersion)
	go func() {
		err := m.Run()
		if err != nil {
			panic(err)
		}
	}()
	m.logger.Info("Engine module started successfully")
	return nil
}

// Stop stops the module.
// Returns an error if stopping fails.
//
// Params:
//   - ctx: context for controlling shutdown.
func (m *Module) Stop(ctx context.Context) error {
	if m.server == nil {
		return nil
	}
	m.logger.Info("Stopping HTTP server...")
	return m.server.Shutdown(ctx)
}
