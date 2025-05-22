//go:build fx
// +build fx

// Path: ./services/record/fx_entry.go
package recordservice

import (
	"MythicStone/global"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto register dependency
}

type Params struct {
	fx.In
	Lc fx.Lifecycle
	/* add what you need in here */
	Db    *gorm.DB      // the database connection todo: use interface to support more advanced jobs
	Redis *redis.Client `optional:"true"`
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
