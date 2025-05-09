// Path: ../services/mythic_dungeon/fx_entry.go
// +build fx
package mythic_dungeonservice

import (
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle,
	/*
	add dependencies here
	*/
) *Service {
	s := New()
	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:s.onStop,
	})
	return s
}
