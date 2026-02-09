//go:build fx && gin
// +build fx,gin

package engine

import (
	"MythicStone/Interface"
	"MythicStone/global"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

// ModuleParams 模块参数
type ModuleParams struct {
	fx.In
	// 基础依赖
	LC fx.Lifecycle

	MiddleWareMgr Interface.MiddleWareManager
	RouteMgr      Interface.RouteManager `optional:"true"`
}

// ModuleResult 模块提供
type ModuleResult struct {
	fx.Out

	Engine Interface.Engine
}

// FxNew creates a new engine module for Fx DI framework.
// Registers lifecycle hooks for start and stop.
// Params:
//   - p: ModuleParams containing dependencies and lifecycle.
//
// Returns:
//   - ModuleResult with the Engine instance.
//   - error if creation fails.
func FxNew(p ModuleParams) (ModuleResult, error) {

	m := New(
		p.MiddleWareMgr,
		//p.RouteMgr,
	)

	// 注册生命周期钩子
	p.LC.Append(fx.Hook{
		OnStart: m.Start,
		OnStop:  m.Stop,
	})

	return ModuleResult{Engine: m}, nil
}

// Invoker is a Fx invoke function for the Engine instance.
// Params:
//   - e: the Engine instance to be invoked.
func Invoker(e Interface.Engine) {

}
