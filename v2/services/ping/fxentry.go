package pingservice

import (
	"MythicStone/v2/engine"
	"MythicStone/v2/models/sys_models"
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
