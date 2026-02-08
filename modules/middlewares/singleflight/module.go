// Package singleflight implements singleflight

package singleflight

import (
	"MythicStone/Interface"
	"MythicStone/modules/system/logger"
	"context"
	"golang.org/x/sync/singleflight"
)

const ModuleVersion = "0.1.0"

// Module
type Module struct {
	logger Interface.Logger // 日志接口
	group  singleflight.Group
}

// New 创建模块实例
func New() *Module {
	return &Module{
		logger: logger.GetLoggerByName("singleflight"),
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


