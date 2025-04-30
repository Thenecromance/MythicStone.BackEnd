package pingservice

import "MythicStone/v2/engine"

func FxNew(engine *engine.Engine) *Service {
	s := &Service{}

	engine.LoadRoute(s.Pong)
	return s
}
