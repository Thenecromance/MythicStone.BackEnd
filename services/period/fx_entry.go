// Path: ../services/period/fx_entry.go
package periodservice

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
