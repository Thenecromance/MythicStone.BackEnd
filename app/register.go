package main

import (
	blizzardModule "MythicStone/modules/remote/blizzard"
	cnModule "MythicStone/modules/remote/cn"
	scheduleModule "MythicStone/modules/schedule"
	storageModule "MythicStone/modules/storage"
	mysqlModule "MythicStone/modules/system/mysql"
	redisModule "MythicStone/modules/system/redis"
	zapModule "MythicStone/modules/system/zap"
	converterservice "MythicStone/services/converter"
	mythic_dungeonservice "MythicStone/services/mythic_dungeon"
	periodservice "MythicStone/services/period"
	pingservice "MythicStone/services/ping"
	playerservice "MythicStone/services/player"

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
		playerservice.FxNew,
		mythic_dungeonservice.FxNew,
		periodservice.FxNew,
		pingservice.FxNew,
	)
}
