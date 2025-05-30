//go:build fx
// +build fx

package mem_cache

import (
	"MythicStone/global"
	factory "MythicStone/modules/factories"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers,
		fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoke))
}

type Params struct {
	fx.In
}

func FxNew(p Params) *MemoryCache {

	persi := Memory()
	return persi
}

func Invoke(fc *factory.CacheFactory, mem *MemoryCache) {
	fc.LoadCache(mem)
}
