//go:build fx
// +build fx

package cdn

import (
	"MythicStone/Interface"
	"go.uber.org/fx"
)

// ModuleParams 模块参数
type ModuleParams struct {
	fx.In

	// 基础依赖
	LC     fx.Lifecycle
	Logger Interface.Logger

	// 添加其他依赖...
}

// ModuleResult 模块提供
type ModuleResult struct {
	fx.Out

	Module *Module
}

// FxModule 创建模块(Fx专用)
func FxModule(p ModuleParams) (ModuleResult, error) {
	// 解析模块配置
	var cfg Config

	m := New(&cfg)

	// 注册生命周期钩子
	p.LC.Append(fx.Hook{
		OnStart: m.Start,
		OnStop:  m.Stop,
	})

	return ModuleResult{Module: m}, nil
}
