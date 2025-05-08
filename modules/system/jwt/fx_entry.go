//go:build fx

package jwtModule

import (
	"MythicStone/modules/system/zap"
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *Module {
	m := &Module{
		logger: logger.SugaredLogger().Named("jwt"),
	}
	lc.Append(fx.Hook{
		OnStart: m.onStart,
		OnStop:  m.onStop,
	})
	return m
}
