package main

import (
	mem_cache "MythicStone/modules/cache/local"
	redis_cache "MythicStone/modules/cache/redis"
	corsModule "MythicStone/modules/http/cors"
	jwtModule "MythicStone/modules/http/jwt"
	scheduleModule "MythicStone/modules/schedule"
	"MythicStone/modules/storage"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	cnModule "MythicStone/modules/thirdparty/cn"
)

var (
	_ = mem_cache.MemoryCache{}
	_ = redis_cache.RedisCache{}
)
var (
	_ = (*corsModule.Module)(nil)
)

// module auto register
var (
	_ = (*cnModule.Module)(nil)
	_ = (*blizzardModule.Module)(nil)

	_ = (*storage.Storage)(nil)
	_ = (*scheduleModule.Module)(nil)
	_ = (*jwtModule.Module)(nil)
)

// // service auto register
// var (
// 	_ = (*playerservice.Service)(nil)
// 	_ = (*periodservice.Service)(nil)
// 	_ = (*converterservice.Service)(nil)
// 	_ = (*mythic_dungeonservice.Service)(nil)
// )

// var (
// 	_ = (*sync_playerservice.Service)(nil)
// )
