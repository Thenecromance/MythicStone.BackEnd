//go:build fx
// +build fx

package factory

import (
	"MythicStone/global"
	"MythicStone/modules/cache"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers,
		fx.Provide(FxNew))
}

func FxNew() *CacheFactory {
	return &CacheFactory{
		container: make([]cache.Cache, 0),
	}
}
