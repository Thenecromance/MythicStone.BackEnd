package playerservice

import "MythicStone/v2/engine"

func Invoker(engine *engine.Engine, s *Service) {
	engine.LoadRoute(s.Handlers())
}
