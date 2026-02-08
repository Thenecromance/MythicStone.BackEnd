// Package i18n implements i18n

package i18n

import (
	"MythicStone/Interface"
	"MythicStone/modules/system/logger"
	"context"
)

const ModuleVersion = "0.1.0"

// Module for i18n
type Module struct {
	logger Interface.Logger // 日志接口
}

// New 创建模块实例
func New() *Module {
	return &Module{
		logger: logger.GetLoggerByName("i18n"),
	}
}

// Start 模块启动逻辑
func (m *Module) Start(ctx context.Context) error {
	return nil
}

// Stop 模块停止逻辑
func (m *Module) Stop(ctx context.Context) error {

	return nil
}
