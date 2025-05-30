//go:build fx && gin
// +build fx,gin

// Path: ../services/period/fx_invoker.go
package periodservice

import "MythicStone/engine"

func Invoker(engine *engine.Engine, s *Service) {
	engine.LoadRoute(s.Handlers())
}
