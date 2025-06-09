//go:build fx && gin
// +build fx,gin

package engine

import (
	"MythicStone/Interface"
	"go.uber.org/fx"
)

// ModuleParams 模块参数
type ModuleParams struct {
	fx.In
	// 基础依赖
	LC fx.Lifecycle

	MiddleWareMgr Interface.MiddleWareManager
	RouteMgr      Interface.RouteManager
}

// ModuleResult 模块提供
type ModuleResult struct {
	fx.Out

	Engine Interface.Engine
}

// FxModule 创建模块(Fx专用)
func FxModule(p ModuleParams) (ModuleResult, error) {

	m := New(
		p.MiddleWareMgr,
		p.RouteMgr,
	)

	// 注册生命周期钩子
	p.LC.Append(fx.Hook{
		OnStart: m.Start,
		OnStop:  m.Stop,
	})

	return ModuleResult{Engine: m}, nil
}
