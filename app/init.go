package main

import (
	blizzardModule "MythicStone/modules/remote/blizzard"

	cnModule "MythicStone/modules/remote/cn"

	scheduleModule "MythicStone/modules/schedule"

	storageModule "MythicStone/modules/storage"

	mysqlModule "MythicStone/modules/system/mysql"

	redisModule "MythicStone/modules/system/redis"

	jwtModule "MythicStone/modules/system/jwt"

	zapModule "MythicStone/modules/system/zap"

	converterservice "MythicStone/services/converter"
	player_seracherservice "MythicStone/services/player_seracher"
	top_ratingservice "MythicStone/services/top_rating"

	mythic_dungeonservice "MythicStone/services/mythic_dungeon"

	periodservice "MythicStone/services/period"

	pingservice "MythicStone/services/ping"

	playerservice "MythicStone/services/player"
)

// module auto register
var (
	_ = (*zapModule.Module)(nil)
	_ = (*redisModule.Module)(nil)
	_ = (*mysqlModule.Module)(nil)

	_ = (*cnModule.Module)(nil)
	_ = (*blizzardModule.Module)(nil)

	_ = (*scheduleModule.Module)(nil)
	_ = (*storageModule.Module)(nil)
	_ = (*jwtModule.Module)(nil)
)

// service auto register
var (
	_ = (*playerservice.Service)(nil)
	_ = (*pingservice.Service)(nil)
	_ = (*periodservice.Service)(nil)
	_ = (*converterservice.Service)(nil)
	_ = (*mythic_dungeonservice.Service)(nil)
	_ = (*top_ratingservice.Service)(nil)
	_ = (*player_seracherservice.Service)(nil)
)
