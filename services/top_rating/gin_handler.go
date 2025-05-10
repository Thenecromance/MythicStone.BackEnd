//go:build gin
// +build gin

// Path: ../services/top_rating/gin_handler.go
package top_ratingservice

import "github.com/gin-gonic/gin"

// Add gin Handle function here

func (s *Service) ginHandlerDemo(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello World",
	})
}
