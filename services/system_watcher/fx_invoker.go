//go:build fx
// +build fx

package system_watcher

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"go.uber.org/fx"
)

func init() {
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

// Invoker 服务调用器
func Invoker(engine Interface.Engine, s *Service) {
	engine.RegisterRoutes(s.Routes()...)
}
