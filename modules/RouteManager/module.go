// Package RouteManager implements RouteManager

package RouteManager

import (
	"MythicStone/Interface"
	"MythicStone/modules/system/logger"
	"context"
)

const ModuleVersion = "0.1.0"

// Module
type Module struct {
	logger Interface.Logger // 日志接口
}

// New 创建模块实例
func New() *Module {
	return &Module{
		logger: logger.GetLoggerByName("RouteManager"),
	}
}

// Start 模块启动逻辑
func (m *Module) Start(ctx context.Context) error {
	m.logger.Info("Starting RouteManager module... Version:", ModuleVersion)
	return nil
}

// Stop 模块停止逻辑
func (m *Module) Stop(ctx context.Context) error {

	return nil
}
