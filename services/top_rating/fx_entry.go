//go:build fx
// +build fx

// Path: ../services/top_rating/fx_entry.go
package top_ratingservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	playerservice "MythicStone/services/player"

	"go.uber.org/fx"
	"gorm.io/gorm"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle
	// ...add other dependencies here...

	DB     *gorm.DB
	Logger Interface.LoggerModule
	Player *playerservice.Service
}

type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := New(p.DB, p.Logger, p.Player)

	p.Lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return Result{Service: s}, nil
}
