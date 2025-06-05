package main

import (
	mem_cache "MythicStone/modules/cache/local"
	redis_cache "MythicStone/modules/cache/redis"
	mysqlModule "MythicStone/modules/database/mysql"
	factory "MythicStone/modules/factories"
	corsModule "MythicStone/modules/http/cors"
	jwtModule "MythicStone/modules/http/jwt"
	scheduleModule "MythicStone/modules/schedule"
	"MythicStone/modules/thirdparty/authorization"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	"MythicStone/services/leaderboard"
	mythic_dungeonservice "MythicStone/services/mythic_dungeon"
	periodservice "MythicStone/services/period"
	playerservice "MythicStone/services/player"
	sync_playerservice "MythicStone/services/sync_player"
)

var (
	_ = (*mem_cache.MemoryCache)(nil)
	_ = (*redis_cache.RedisCache)(nil)
	_ = (*mysqlModule.Module)(nil)
	_ = (*factory.CacheFactory)(nil)

	_ = (*corsModule.Module)(nil)
)

// module auto register
var (
	_ = (*cnModule.Module)(nil)
	_ = (*blizzardModule.Module)(nil)

	_ = (storage.Storage)(nil)
	_ = (*scheduleModule.Module)(nil)
	_ = (*jwtModule.Module)(nil)
)

// service auto register
var (
	_ = (*playerservice.Service)(nil)
	_ = (*periodservice.Service)(nil)
	_ = (*converterservice.Service)(nil)
	_ = (*mythic_dungeonservice.Service)(nil)
)

var (
	_ = (*sync_playerservice.Service)(nil)
)

var (
	_ = (*leaderboard.Service)(nil)
)

// todo
//var (
//	_ = (*authorization.Module)(nil)
//)
