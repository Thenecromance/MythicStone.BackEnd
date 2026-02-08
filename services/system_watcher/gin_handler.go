//go:build gin
// +build gin

package system_watcher

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func (s *Service) getSystemStatus(ctx *gin.Context) {

	ctx.JSON(http.StatusOK, s.current)
}
