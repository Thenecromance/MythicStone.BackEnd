//go:build fx && gin
// +build fx,gin

// Path: ../services/period/fx_invoker.go
package periodservice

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
