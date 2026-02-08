//go:build fx
// +build fx

// Path: ../services/sync_player/fx_entry.go
package sync_playerservice

import (
	"MythicStone/global"
	"MythicStone/models/model"
	"MythicStone/modules/database"
	scheduleModule "MythicStone/modules/schedule"
	"MythicStone/modules/system/Events"
	"MythicStone/modules/system/logger"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	playerservice "MythicStone/services/player"
	"go.uber.org/fx"
)

//----------------------------------------------------------------------------------

// init registers the FxNew provider and Invoker with the global dependency injection system.
// This ensures the service is available for injection and its lifecycle hooks are managed.
func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto reigster dependency

	// if this service don't need to be triggered by yourself, comment this line
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

// Params defines the dependencies required to construct the sync_player service.
// It uses Uber Fx's dependency injection to provide these fields.
type Params struct {
	fx.In
	Lc fx.Lifecycle
	/* add what you need in here */
	Cn            *cnModule.Module // cn module, optional
	Playerservice *playerservice.Service
	Period        *periodservice.Service
	Converter     *converterservice.Service
	Db            database.Persistence
	Event         *Events.Module
	Scheduler     *scheduleModule.Module
}

// Result wraps the constructed Service for Fx's dependency injection output.
type Result struct {
	fx.Out
	Service *Service
}

// FxNew is the constructor for the sync_player service.
// It performs database migration, creates the service instance, schedules a periodic job,
// and registers lifecycle hooks for starting and stopping the service.
func FxNew(p Params) (Result, error) {
	p.Db.GetDB().AutoMigrate(&model.PrepareToSync{}, &model.DungeonPeriodHistory{}, &model.BestDungeonHistory{})
	s := New(
		p.Cn,
		p.Playerservice,
		p.Period,
		p.Converter,
		logger.GetLoggerByName("sync_player"),
		p.Db.GetDB(),
		p.Event)

	p.Scheduler.AddSchedule("0 0 5 * * 2", s.doUpdate) //every Tuesday at 5:00 AM

	p.Lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return Result{Service: s}, nil
}
