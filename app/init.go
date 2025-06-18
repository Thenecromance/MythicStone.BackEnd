package main

import (
	"MythicStone/modules/MiddleWareManager"
	"MythicStone/modules/RouteManager"
	mem_cache "MythicStone/modules/cache/local"
	redis_cache "MythicStone/modules/cache/redis"
	mysqlModule "MythicStone/modules/database/mysql"
	"MythicStone/modules/engine"
	factory "MythicStone/modules/factories"
	corsModule "MythicStone/modules/middlewares/cors"
	jwtModule "MythicStone/modules/middlewares/jwt"
	"MythicStone/modules/middlewares/singleflight"
	scheduleModule "MythicStone/modules/schedule"
	"MythicStone/modules/storage"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	"MythicStone/services/leaderboard"
	mythic_dungeonservice "MythicStone/services/mythic_dungeon"
	periodservice "MythicStone/services/period"
	"MythicStone/services/state_machine"
	sync_playerservice "MythicStone/services/sync_player"
	"MythicStone/services/system_watcher"
	"MythicStone/services/top_rating"
)

var _ = (*engine.Module)(nil)
var _ = (*MiddleWareManager.Module)(nil)
var _ = (*RouteManager.Module)(nil)

// middle ware list
var (
	_ = (*jwtModule.Module)(nil)
	_ = (*corsModule.Module)(nil)
	_ = (*singleflight.Module)(nil)
)

// storage list
var (
	_ = (*mem_cache.MemoryCache)(nil)
	_ = (*redis_cache.RedisCache)(nil)
	_ = (*mysqlModule.Module)(nil)
	_ = (*factory.CacheFactory)(nil)
	_ = (storage.Storage)(nil)
)

// api modules
var (
	_ = (*scheduleModule.Module)(nil)
	_ = (*blizzardModule.Module)(nil)
	_ = (*cnModule.Module)(nil)
)

// service support
var (
	_ = (*converterservice.Service)(nil)
	_ = (*periodservice.Service)(nil)
	_ = (*mythic_dungeonservice.Service)(nil)
	_ = (*leaderboard.Service)(nil)
	//_ = (*leaderboard.Service)(nil)

	_ = (*state_machine.Service)(nil)
	_ = (*top_rating.Service)(nil)
	_ = (*sync_playerservice.Service)(nil)
)

// system service
var (
	_ = (*system_watcher.Service)(nil)
)

//var (
//	_ = (*memcache.MemoryCache)(nil)
//	_ = (*rediscache.RedisCache)(nil)
//	_ = (*mysqlModule.Module)(nil)
//	_ = (*factory.CacheFactory)(nil)
//
//	//_ = (*corsModule.Module)(nil)
//)
//
//// module auto register
//var (
//	_ = (*cnModule.Module)(nil)
//	_ = (*blizzardModule.Module)(nil)
//
//	_ = (storage.Storage)(nil)
//	_ = (*scheduleModule.Module)(nil)
//	//_ = (*jwtModule.Module)(nil)
//)
//
//// service auto register
//var (
//	_ = (*playerservice.Service)(nil)
//	_ = (*periodservice.Service)(nil)
//	_ = (*converterservice.Service)(nil)
//	_ = (*mythicdungeonservice.Service)(nil)
//)
//var _ = (*state_machine.Service)(nil)
//var _ = (*top_rating.Service)(nil)
//var _ = (*sync_playerservice.Service)(nil)
//
//var (
//	_ = (*leaderboard.Service)(nil)
//)
