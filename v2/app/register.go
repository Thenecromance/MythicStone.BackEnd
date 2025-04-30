package main

import (
	mysqlModule "MythicStone/v2/modules/mysql"
	redisModule "MythicStone/v2/modules/redis"
	blizzardModule "MythicStone/v2/modules/remote/blizzard"
	cnModule "MythicStone/v2/modules/remote/cn"
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"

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
		redisModule.New,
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
