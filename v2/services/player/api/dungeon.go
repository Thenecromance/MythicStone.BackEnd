package api

import (
	"MythicStone/v2/Interface"

	"github.com/gin-gonic/gin"
)

func init() {
	// dungeon system
	entries = append(entries,
		rolePeriodDungeon,
		roleBestDungeon)
}

var rolePeriodDungeon = Interface.API{
	Path:   "/period",
	Desc:   "获取玩家当前赛季的副本信息",
	Method: "GET",
	Handler: Interface.Handler{
		Handler: getRolePeriodDungeon,
	},
}

func getRolePeriodDungeon(ctx *gin.Context) {
	//TODO implement me
	panic("implement me")
}

var roleBestDungeon = Interface.API{
	Path:   "/dungeon",
	Desc:   "获取玩家最佳副本信息",
	Method: "GET",
	Handler: Interface.Handler{
		Handler: getRoleBestDungeon,
	},
}

func getRoleBestDungeon(ctx *gin.Context) {
	//TODO implement me
	panic("implement me")
}
