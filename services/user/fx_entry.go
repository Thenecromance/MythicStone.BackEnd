//go:build fx
// +build fx

package user

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"MythicStone/modules/storage"

	"go.uber.org/fx"
)

// init registers the FxNew provider and Invoker with the global dependency injection system.
// This ensures the service is available for injection and its lifecycle hooks are managed.
func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto reigster dependency

	// if this service don't need to be triggered by yourself, comment this line
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

// Params 依赖参数
type Params struct {
	fx.In

	// 基础依赖
	LC     fx.Lifecycle
	Logger Interface.Logger // 日志组件

	// 数据库依赖
	Storage storage.Storage
	// 添加其他依赖...
}

// Result 依赖提供结果
type Result struct {
	fx.Out

	Service *Service
}

// FxNew 创建服务(Fx专用)
func FxNew(p Params) (Result, error) {

	s := New(p.Logger, p.Storage)

	// 注册生命周期钩子
	p.LC.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})

	return Result{Service: s}, nil
}
