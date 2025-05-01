package main

import (
	blizzardModule "MythicStone/v2/modules/remote/blizzard"
	cnModule "MythicStone/v2/modules/remote/cn"
	scheduleModule "MythicStone/v2/modules/schedule"
	mysqlModule "MythicStone/v2/modules/system/mysql"
	redisModule "MythicStone/v2/modules/system/redis"
	zapModule "MythicStone/v2/modules/system/zap"

	converterservice "MythicStone/v2/services/converter"
	pingservice "MythicStone/v2/services/ping"
	playerservice "MythicStone/v2/services/player"

	"go.uber.org/fx"
)

func registerLogicModule() fx.Option {
	return fx.Provide(

		// api modules
		cnModule.FxNew,
		blizzardModule.FxNew,
	)
}
func registerBaseModule() fx.Option {
	return fx.Provide(
		// modules
		zapModule.FxNew,
		scheduleModule.FxNew,
		mysqlModule.FxNew,
		redisModule.FxNew,
	)
}
func registerServices() fx.Option {
	return fx.Provide(
		// service support
		converterservice.FxNew,
		playerservice.FxNew,
		pingservice.FxNew,
	)
}
