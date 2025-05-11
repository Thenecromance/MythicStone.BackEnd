//go:build fx
// +build fx

package pingservice

import (
	"MythicStone/engine"
	"MythicStone/global"
	"MythicStone/models/sys_models"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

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
