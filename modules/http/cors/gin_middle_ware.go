//go:build gin
// +build gin

package corsModule

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func (m *Module) MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置CORS头
		origin := c.GetHeader("Origin")
		if m.isAllowedOrigin(origin) { // 应该实现origin验证逻辑
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		}
		c.Writer.Header().Set("Access-Control-Allow-Credentials", m.allowCredentials)
		c.Writer.Header().Set("Access-Control-Allow-Headers", m.allowHeaders)
		c.Writer.Header().Set("Access-Control-Allow-Methods", m.allowMethods)
		c.Writer.Header().Set("Access-Control-Expose-Headers", m.exposeHeaders)
		c.Writer.Header().Set("Access-Control-Max-Age", m.maxAge)
		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent) // 明确使用http包的状态码
			return
		}
		c.Next()
	}
}

// 辅助函数：检查origin是否允许
func (m *Module) isAllowedOrigin(origin string) bool {
	// 实现你的origin验证逻辑
	// 例如：return m.allowOrigin == "*" || strings.Contains(m.allowOrigin, origin)

	return m.allowOrigin == "*" || strings.Contains(m.allowOrigin, origin)
}
