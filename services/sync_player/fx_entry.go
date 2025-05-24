//go:build fx
// +build fx

// Path: ../services/sync_player/fx_entry.go
package sync_playerservice

import (
	"MythicStone/global"
	"MythicStone/modules/database"
	scheduleModule "MythicStone/modules/schedule"
	"MythicStone/modules/system/Events"
	"MythicStone/modules/system/logger"
	playerservice "MythicStone/services/player"
	"MythicStone/services/sync_player/model"

	"go.uber.org/fx"
)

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

	Playerservice *playerservice.Service
	Db            database.Persistence
	Event         *Events.Module
	Scheduler     *scheduleModule.Module
}

type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	p.Db.GetDB().AutoMigrate(&model.PendingToSync{})
	s := New(p.Playerservice, logger.GetLoggerByName("sync_player"), p.Db.GetDB(), p.Event)
	p.Scheduler.AddSchedule("0 0 5 * * 4", s.jobUpdateDataInDB)

	p.Lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return Result{Service: s}, nil
}
