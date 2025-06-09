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
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

const ModuleVersion = "0.1.0"

// Module Engine Module
type Module struct {
	logger          Interface.Logger
	middle_ware_mgr Interface.MiddleWareManager
	route_mgr       Interface.RouteManager

	// ---------------

	server *http.Server
}

func (m *Module) RegisterMiddleWares(middlewares ...*sys_models.MiddleWare) error {
	if m.middle_ware_mgr == nil {
		m.logger.Error("MiddleWareManager is not initialized")
		return errors.New("MiddleWareManager is not initialized")
	}
	for _, mw := range middlewares {
		if mw.HandlerFunc == nil {
			m.logger.Error("Middleware handler function is nil for:", mw.Name)
			return errors.New("middleware handler function is nil")
		}
		if err := m.middle_ware_mgr.Register(mw); err != nil {
			m.logger.Error("Failed to register middleware:", mw.Name, "Error:", err)
			return err
		}
		m.logger.Info("Registered middleware:", mw.Name)
	}
	return nil
}

func (m *Module) RegisterRoutes(routes ...*sys_models.Route) error {
	if m.route_mgr == nil {
		m.logger.Error("RouteManager is not initialized")
		return errors.New("RouteManager is not initialized")
	}

	for _, route := range routes {
		if route.HandlerFunc == nil {
			m.logger.Error("Route handler function is nil for:", route.Path)
			return errors.New("route handler function is nil")
		}
		if err := m.route_mgr.Register(route); err != nil {
			m.logger.Error("Failed to register route:", route.Path, "Error:", err)
			return err
		}
		m.logger.Info("Registered route:", route.Path)
	}
	return nil
}

func (m *Module) RegisterRouteToGroup(group string, route ...sys_models.Route) error {

	panic("implement me")

}

func (m *Module) Run() error {

	m.logger.Info("Starting HTTP server...")
	if err := m.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		m.logger.Error("Failed to start server: ", err)
	}
	return nil
}

func (m *Module) GetMiddleWareManager() Interface.MiddleWareManager {
	return m.middle_ware_mgr
}

func (m *Module) GetRouteManager() Interface.RouteManager {
	return m.route_mgr
}

// New 创建模块实例
func New(
	middleWareMgr Interface.MiddleWareManager,
	routeMgr Interface.RouteManager) *Module {

	return &Module{
		logger:          logger.GetLoggerByName("engine"),
		middle_ware_mgr: middleWareMgr,
		route_mgr:       routeMgr,
		server: &http.Server{
			Addr:           ":8080", // 默认端口，可以根据需要修改
			Handler:        gin.Default(),
			ReadTimeout:    5 * time.Second,
			WriteTimeout:   10 * time.Second,
			IdleTimeout:    120 * time.Second,
			MaxHeaderBytes: 1 << 19, // 512 KB
		},
	}
}

// Start 模块启动逻辑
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

// Stop 模块停止逻辑
func (m *Module) Stop(ctx context.Context) error {

	return nil
}
