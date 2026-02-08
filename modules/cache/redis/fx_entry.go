//go:build fx
// +build fx

package redis_cache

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

func FxNew(p Params) *RedisCache {
	persi := Redis()
	return persi
}
func Invoke(fc *factory.CacheFactory, redis *RedisCache) {
	fc.LoadCache(redis)
}
