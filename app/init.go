package main

import (
	memcache "MythicStone/modules/cache/local"
	rediscache "MythicStone/modules/cache/redis"
	mysqlModule "MythicStone/modules/database/mysql"
	factory "MythicStone/modules/factories"
	scheduleModule "MythicStone/modules/schedule"
	"MythicStone/modules/storage"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	"MythicStone/services/leaderboard"
	mythicdungeonservice "MythicStone/services/mythic_dungeon"
	periodservice "MythicStone/services/period"
	playerservice "MythicStone/services/player"
	"MythicStone/services/state_machine"
	sync_playerservice "MythicStone/services/sync_player"
	"MythicStone/services/top_rating"
)

var (
	_ = (*memcache.MemoryCache)(nil)
	_ = (*rediscache.RedisCache)(nil)
	_ = (*mysqlModule.Module)(nil)
	_ = (*factory.CacheFactory)(nil)

	//_ = (*corsModule.Module)(nil)
)

// module auto register
var (
	_ = (*cnModule.Module)(nil)
	_ = (*blizzardModule.Module)(nil)

	_ = (storage.Storage)(nil)
	_ = (*scheduleModule.Module)(nil)
	//_ = (*jwtModule.Module)(nil)
)

// service auto register
var (
	_ = (*playerservice.Service)(nil)
	_ = (*periodservice.Service)(nil)
	_ = (*converterservice.Service)(nil)
	_ = (*mythicdungeonservice.Service)(nil)
)
var _ = (*state_machine.Service)(nil)
var _ = (*top_rating.Service)(nil)
var _ = (*sync_playerservice.Service)(nil)

var (
	_ = (*leaderboard.Service)(nil)
)

// todo
//var (
//	_ = (*authorization.Module)(nil)
//)
