package main

import (
	apicontrolModule "MythicStone/v2/modules/apicontrol"
	mysqlModule "MythicStone/v2/modules/mysql"
	redisModule "MythicStone/v2/modules/redis"
	blizzardModule "MythicStone/v2/modules/remote/blizzard"
	cnModule "MythicStone/v2/modules/remote/cn"
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"
	blacklistservice "MythicStone/v2/services/blacklist"
	clientservice "MythicStone/v2/services/client"
	converterservice "MythicStone/v2/services/converter"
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
		apicontrolModule.New,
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
		clientservice.FxNew,
		playerservice.FxNew,
		blacklistservice.FxNew,
	)
}
