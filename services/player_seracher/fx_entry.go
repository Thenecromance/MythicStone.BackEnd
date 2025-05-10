//go:build fx
// +build fx

// Path: ../services/player_seracher/fx_entry.go
package player_seracherservice

import (
	"MythicStone/Interface"
	"MythicStone/global"

	"go.uber.org/fx"
	"gorm.io/gorm"
)

//----------------------------------------------------------------------------------

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto reigster dependency

	// if this service don't need to be triggered by yourself, comment this line
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle,
	db *gorm.DB,
	logger Interface.LoggerModule,
) *Service {
	s := New()
	s.reader = db
	s.logger = logger.GetLoggerByName("player_seracher")

	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return s
}
