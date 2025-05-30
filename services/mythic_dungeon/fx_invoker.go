//go:build fx
// +build fx

// Path: ../services/mythic_dungeon/fx_invoker.go
package mythic_dungeonservice

import "MythicStone/engine"

func Invoker(engine *engine.Engine, s *Service) {
	engine.LoadRoute(s.Handlers())
}
