package pingservice

import (
	"MythicStone/engine"
	"MythicStone/models/sys_models"
)

func FxNew() *Service {
	s := &Service{}

	return s
}

func Invoker(engine *engine.Engine, s *Service) {
	engine.LoadRoute([]sys_models.Handlers{
		{
			Method:  "GET",
			Path:    "/ping",
			Handler: s.Pong,
		},
	})
}
