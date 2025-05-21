//go:build gin
// +build gin

// Path: ../services/user/gin_handler.go

package userservice

import "github.com/gin-gonic/gin"

// Add gin Handle function here

func (s *Service) ginHandlerDemo(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello World",
	})
}
