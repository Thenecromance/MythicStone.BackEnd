//go:build gin
// +build gin

package corsModule

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"strings"
	"time"
)

func (m *Module) MiddleWare() gin.HandlerFunc {
	/*func(c *gin.Context) {
		// 设置CORS头
		origin := c.GetHeader("Origin")
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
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
	}*/

	/*	m.exposeHeaders = viper.GetString("cors.expose_headers")
		m.maxAge = viper.GetString("cors.max_age")
		m.allowCredentials = viper.GetString("cors.allow_credentials")*/
	return cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{m.allowHeaders},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}

// 辅助函数：检查origin是否允许
func (m *Module) isAllowedOrigin(origin string) bool {
	// 实现你的origin验证逻辑
	// 例如：return m.allowOrigin == "*" || strings.Contains(m.allowOrigin, origin)
	return true
	return strings.Contains(m.allowOrigin, origin)
}
