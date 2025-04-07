package api

import (
	"MythicStone/v2/Interface"
	"github.com/gin-gonic/gin"
)

func init() {

	// basic info
	entries = append(entries,
		playerInfo,
	)

}

var playerInfo = Interface.API{
	Path:   "/info",
	Desc:   "获取玩家信息",
	Method: "GET",
	Handler: Interface.Handler{
		Handler: getPlayerInfo,
	},
}

func getPlayerInfo(ctx *gin.Context) {
	//TODO implement me
	panic("implement me")
}
