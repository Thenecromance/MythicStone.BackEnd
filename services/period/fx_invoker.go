//go:build fx && gin
// +build fx,gin

// Path: ../services/period/fx_invoker.go
package periodservice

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

func InvokerV2(e Interface.Engine, s *Service) {
	e.RegisterRoutes(s.HandlersV2()...)
}
