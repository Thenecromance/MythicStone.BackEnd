//go:build fx
// +build fx

package mem_cache

import (
	"MythicStone/global"
	"MythicStone/modules/cache"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
}

type Result struct {
	fx.Out
	Cache cache.Cache
}

func FxNew(p Params) (Result, error) {
	persi := Memory()
	return Result{Cache: persi}, nil
}

func Entry() interface{} { return nil }
