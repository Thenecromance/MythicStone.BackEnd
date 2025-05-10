//go:build fx
// +build fx

// Path: ../services/top_rating/fx_entry.go
package top_ratingservice

import (
	"MythicStone/global"

	"go.uber.org/fx"
)

// ------------------PLEASE PLACE THIS CODE INTO THE app/init.go FILE------------------

//----------------------------------------------------------------------------------

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto reigster dependency

	// if this service don't need to be triggered by yourself, comment this line
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle,
	zapMod *zapModule.Module,
) *Service {
	s := New()
	s.logger = global.ZapLogger.Named("top_rating")
	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return s
}
