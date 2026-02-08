// Package MiddleWareManager implements MiddleWareManager

package MiddleWareManager

import (
	"MythicStone/Interface"
	"MythicStone/models/sys_models"
	"MythicStone/modules/system/logger"
	"context"
	"fmt"
)

const ModuleVersion = "0.1.0"

// Module controls the MiddleWareManager module
type Module struct {
	logger Interface.Logger // 日志接口

	nameToMiddleWares map[string]*sys_models.MiddleWare // 存储中间件的映射

}

func (m *Module) Get(name string) (*sys_models.MiddleWare, error) {
	if mw, exists := m.nameToMiddleWares[name]; exists {
		m.logger.Debugf("Retrieved middleWare: %s, Handler: %s", mw.Name, mw.Handler)
		return mw, nil
	}

	return nil, fmt.Errorf("middleWare not found: %s", name)

}

func (m *Module) Register(middlewares ...*sys_models.MiddleWare) error {
	for _, mw := range middlewares {
		if _, exists := m.nameToMiddleWares[mw.Name]; exists {
			m.logger.Errorf("middleWare already exists: %s, Handler: %s", mw.Name, mw.Handler)
		}
		m.nameToMiddleWares[mw.Name] = mw
		m.logger.Infof("Registered \nmiddleWare: %s \nHandler: %s\n", mw.Name, mw.Handler)
	}
	return nil
}

func (m *Module) List() []*sys_models.MiddleWare {
	var middlewares []*sys_models.MiddleWare
	for _, mw := range m.nameToMiddleWares {
		middlewares = append(middlewares, mw)
	}
	m.logger.Debugf("Listed middleWares: %d items", len(middlewares))
	return middlewares
}

// New 创建模块实例
func New() *Module {
	return &Module{
		logger:            logger.GetLoggerByName("MiddleWareManager"),
		nameToMiddleWares: make(map[string]*sys_models.MiddleWare),
	}
}

// Start 模块启动逻辑
func (m *Module) Start(ctx context.Context) error {
	m.logger.Info("Starting middle ware manager module... Version:", ModuleVersion)
	return nil
}

// Stop 模块停止逻辑
func (m *Module) Stop(ctx context.Context) error {

	return nil
}
