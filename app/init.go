package main

import (
	memcache "MythicStone/modules/cache/local"
	rediscache "MythicStone/modules/cache/redis"
	mysqlModule "MythicStone/modules/database/mysql"
	"MythicStone/modules/encoding/JsonEncoding"
	"MythicStone/modules/encoding/MsgPackEncoding"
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
	sync_playerservice "MythicStone/services/sync_player"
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
var (
	_ = (*JsonEncoding.JsonCompressor)(nil)
	_ = (*MsgPackEncoding.MsgPackCompressor)(nil)
)
var _ = (*sync_playerservice.Service)(nil)

var (
	_ = (*leaderboard.Service)(nil)
)

// todo
//var (
//	_ = (*authorization.Module)(nil)
//)
