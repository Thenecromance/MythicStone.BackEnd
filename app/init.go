package main

import (
	"MythicStone/modules/MiddleWareManager"
	"MythicStone/modules/RouteManager"
	"MythicStone/modules/engine"
	corsModule "MythicStone/modules/middlewares/cors"
	jwtModule "MythicStone/modules/middlewares/jwt"
	"MythicStone/modules/middlewares/singleflight"
)

var _ = (*engine.Module)(nil)
var _ = (*MiddleWareManager.Module)(nil)
var _ = (*RouteManager.Module)(nil)

var (
	_ = (*jwtModule.Module)(nil)
	_ = (*corsModule.Module)(nil)
	_ = (*singleflight.Module)(nil)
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
