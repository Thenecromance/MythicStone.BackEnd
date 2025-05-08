package playerservice

import (
	"MythicStone/engine"
)

func Invoker(engine *engine.Engine, s *Service) {
	engine.LoadRoute(s.Handlers())
}
