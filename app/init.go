package main

import (
	"MythicStone/modules/thirdparty/authorization"
)

//
//var (
//	_ = (*mem_cache.MemoryCache)(nil)
//	_ = (*redis_cache.RedisCache)(nil)
//	_ = (*mysqlModule.Module)(nil)
//	_ = (*factory.CacheFactory)(nil)
//
//	_ = (*corsModule.Module)(nil)
//)
//
//// module auto register
//var (
//	_ = (*cnModule.Module)(nil)
//	_ = (*blizzardModule.Module)(nil)
//
//	_ = (storage.Storage)(nil)
//	_ = (*scheduleModule.Module)(nil)
//	_ = (*jwtModule.Module)(nil)
//)
//
//// service auto register
//var (
//	_ = (*playerservice.Service)(nil)
//	_ = (*periodservice.Service)(nil)
//	_ = (*converterservice.Service)(nil)
//	_ = (*mythic_dungeonservice.Service)(nil)
//)
//
//var (
//	_ = (*sync_playerservice.Service)(nil)
//)
//
//var (
//	_ = (*leaderboard.Service)(nil)
//)

var (
	_ = (*authorization.Module)(nil)
)
