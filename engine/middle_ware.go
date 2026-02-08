package engine

import (
	"MythicStone/Interface"

	"github.com/gin-gonic/gin"
)

type middleWareMgr struct {
	logger      Interface.Logger
	middleWares map[string]gin.HandlerFunc
}
