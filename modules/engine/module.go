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
	logger        Interface.Logger
	middleWareMgr Interface.MiddleWareManager
	routeMgr      Interface.RouteManager

	// ---------------
	gin    *gin.Engine
	server *http.Server
}

func (m *Module) RegisterMiddleWares(middlewares ...*sys_models.MiddleWare) error {
	if m.middleWareMgr == nil {
		m.logger.Error("MiddleWareManager is not initialized")
		return errors.New("MiddleWareManager is not initialized")
	}
	for _, mw := range middlewares {
		if mw.HandlerFunc == nil {
			m.logger.Error("Middleware handler function is nil for:", mw.Name)
			return errors.New("middleware handler function is nil")
		}
		if err := m.middleWareMgr.Register(mw); err != nil {
			m.logger.Error("Failed to register middleware:", mw.Name, "Error:", err)
			return err
		}
		m.logger.Info("Registered middleware:", mw.Name)
	}
	return nil
}

func (m *Module) getRequiredMiddleWares(mw ...string) (mwList []gin.HandlerFunc) {
	mwList = make([]gin.HandlerFunc, 0, len(mw))
	for _, name := range mw {
		if tar, err := m.middleWareMgr.Get(name); err != nil && tar != nil {
			mwList = append(mwList, tar.HandlerFunc)
		} else {
			m.logger.Error("Middleware not found or error getting middleware:", name, "Error:", err)
			return nil
		}
	}
	return mwList
}

func (m *Module) RegisterRoutes(routes ...*sys_models.Route) error {
	for _, route := range routes {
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

func (m *Module) RegisterRouteToGroup(group string, route ...sys_models.Route) error {
	g := m.gin.Group(group)
	for _, r := range route {
		if r.HandlerFunc == nil {
			m.logger.Error("Route handler function is nil for:", r.Path)
			return errors.New("route handler function is nil")
		}
		g.Handle(r.Method, r.Path, r.HandlerFunc)
		m.logger.Info("Registered route:", r.Path, "on group:", group)
	}
	return nil
}

func (m *Module) Run() error {

	m.logger.Info("Starting HTTP server...")
	if err := m.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		m.logger.Error("Failed to start server: ", err)
	}
	return nil
}

func (m *Module) GetMiddleWareManager() Interface.MiddleWareManager {
	return m.middleWareMgr
}

func (m *Module) GetRouteManager() Interface.RouteManager {
	return m.routeMgr
}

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
