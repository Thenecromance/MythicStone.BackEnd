//go:build fx
// +build fx

// Path: ../services/top_rating/fx_entry.go
package top_ratingservice

import (
	"MythicStone/global"

	"go.uber.org/fx"
)

//------------------PLEASE PLACE THIS CODE INTO THE app/init.go FILE------------------
// this code is used to declare the dependency of this service in app/init.go (to let app auto load package)

//----------------------------------------------------------------------------------

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto reigster dependency

	// if this service don't need to be triggered by yourself, comment this line
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle
	/* add what you need in here */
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
