//go:build fx
// +build fx

package system_watcher

import (
	"MythicStone/global"
	"MythicStone/modules/storage"
	"MythicStone/modules/system/logger"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
}

// Params 依赖参数
type Params struct {
	fx.In

	// 基础依赖
	LC fx.Lifecycle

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
	s := New(p.Storage, logger.GetLoggerByName("system watcher"))

	// 注册生命周期钩子
	p.LC.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})

	return Result{Service: s}, nil
}
