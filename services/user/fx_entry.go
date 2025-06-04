//go:build fx
// +build fx

package user

import (
	"MythicStone/Interface"
	"MythicStone/models/sys_models"
	"MythicStone/modules/storage"

	"go.uber.org/fx"
)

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

	p.Storage.Migrate(&sys_models.User{})
	s := New(p.Logger, p.Storage)

	// 注册生命周期钩子
	p.LC.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})

	return Result{Service: s}, nil
}
