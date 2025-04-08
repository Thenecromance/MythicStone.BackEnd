package api

import (
	"MythicStone/v2/Interface"

	"github.com/gin-gonic/gin"
)

func init() {
	//rating system
	entries = append(entries,
		roleRating,
		bestRating)

}

var roleRating = Interface.API{
	Path:    "/player/rating",
	Desc:    "获取玩家段位",
	Method:  "GET",
	Handler: Interface.SimpleHandler(getRoleRating),
}

func getRoleRating(ctx *gin.Context) {
	//TODO implement me
	panic("implement me")
}

var bestRating = Interface.API{
	Path:    "/best",
	Desc:    "获取玩家最佳段位",
	Method:  "GET",
	Handler: Interface.SimpleHandler(getBNetRating),
}

func getBNetRating(ctx *gin.Context) {
	panic("implement me")
}
