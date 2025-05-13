//go:build fx
// +build fx

// Path: ../services/sync_player/fx_invoker.go

package sync_playerservice

import "MythicStone/engine"

func Invoker(engine *engine.Engine, s *Service) {
	engine.LoadRoute(s.Handlers())
}
