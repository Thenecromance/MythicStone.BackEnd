//go:build fx
// +build fx

// Path: ../services/mythic_dungeon/fx_entry.go
package mythic_dungeonservice

import (
	"MythicStone/global"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle
}
type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := New()
	p.Lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return Result{Service: s}, nil
}
