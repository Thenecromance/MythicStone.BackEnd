//go:build fx
// +build fx

// Path: ../services/player_seracher/fx_entry.go
package player_seracherservice

import (
	"MythicStone/global"

	"go.uber.org/fx"
)

//----------------------------------------------------------------------------------

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto reigster dependency

	// if this service don't need to be triggered by yourself, comment this line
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
