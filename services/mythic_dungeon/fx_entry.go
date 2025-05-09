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

func FxNew(lc fx.Lifecycle,

/*
add dependencies here
*/
) *Service {
	s := New()
	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return s
}
