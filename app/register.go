package main

import (
	"MythicStone/modules/remote/blizzard"
	"MythicStone/modules/remote/cn"
	"MythicStone/modules/schedule"
	"MythicStone/modules/storage"
	"MythicStone/modules/system/mysql"
	"MythicStone/modules/system/redis"
	"MythicStone/modules/system/zap"
	"MythicStone/services/converter"
	"MythicStone/services/mythicdungeon"
	"MythicStone/services/ping"
	"MythicStone/services/player"
	"go.uber.org/fx"
)

func logicModules() fx.Option {
	return fx.Provide(
		// api modules
		cnModule.FxNew,
		blizzardModule.FxNew,
	)
}
func systemModules() fx.Option {
	return fx.Provide(
		// modules
		zapModule.FxNew,
		scheduleModule.FxNew,
		mysqlModule.FxNew,
		redisModule.FxNew,

		storageModule.FxNew,
	)
}

func services() fx.Option {
	return fx.Provide(
		// service support
		converterservice.FxNew,
		mythicdungeonservice.FxNew,
		playerservice.FxNew,
		pingservice.FxNew,
	)
}
