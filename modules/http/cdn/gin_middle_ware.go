//go:build gin
// +build gin

package cdn

import "github.com/gin-gonic/gin"

func (m *Module) MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "private, max-age=31536000, immutable")
	}
}
