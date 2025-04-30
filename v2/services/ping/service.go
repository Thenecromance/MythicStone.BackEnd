package pingservice

import "github.com/gin-gonic/gin"

type Service struct{}

func (s *Service) Pong(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"message": "pong",
	})
}
