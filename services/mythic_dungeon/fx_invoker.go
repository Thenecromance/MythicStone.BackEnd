//go:build fx
// +build fx

// Path: ../services/mythic_dungeon/fx_invoker.go
package mythic_dungeonservice

import (
	"MythicStone/Interface"
	"MythicStone/global"

	"go.uber.org/fx"
)

func init() {
	global.Invokers = append(global.Invokers, fx.Invoke(InvokerV2))
}
func InvokerV2(e Interface.Engine, s *Service) {
	e.RegisterRoutes(s.HandlersV2()...)
}
