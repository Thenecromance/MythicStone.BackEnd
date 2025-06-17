//go:build fx
// +build fx

// Path: ../services/mythic_dungeon/fx_invoker.go
package mythic_dungeonservice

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
