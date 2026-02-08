//go:build fx
// +build fx

package mem_cache

import (
	factory "MythicStone/modules/factories"

	"go.uber.org/fx"
)

func init() {
	/*	global.Providers = append(global.Providers,
		fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoke))*/
}

type Params struct {
	fx.In

	LC fx.Lifecycle
}

func FxNew(p Params) *MemoryCache {

	persi := Memory()
	// 注册生命周期钩子
	p.LC.Append(fx.Hook{
		OnStart: persi.onStart,
		OnStop:  persi.onStop,
	})
	return persi
}

func Invoke(fc *factory.CacheFactory, mem *MemoryCache) {
	fc.LoadCache(mem)
}
