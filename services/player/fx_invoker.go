//go:build fx && gin
// +build fx,gin

package playerservice

import (
	"MythicStone/Interface"
	"MythicStone/engine"
	"MythicStone/global"
	"go.uber.org/fx"
)

func init() {

	global.Invokers = append(global.Invokers, fx.Invoke(InvokerV2))
}

func Invoker(engine *engine.Engine, s *Service) {
	engine.LoadApi(s.Handlers())
}

func InvokerV2(engine Interface.Engine, s *Service) {
	engine.RegisterRoutes(s.Routes()...)
}
