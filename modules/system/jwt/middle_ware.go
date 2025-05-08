//go:build gin || dev

package jwtModule

import (
	ContextKey "MythicStone/v1/global/Context"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func (m *Module) MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := jwt.Parse(c.GetHeader("Authorization"), func(token *jwt.Token) (interface{}, error) {
			return m.key, nil
		})
		if err != nil {
			c.JSON(401, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		if token.Valid {
			c.Set(ContextKey.UserID, token.Claims.(jwt.MapClaims)["userID"])
			c.Next()
		} else {
			c.JSON(401, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}
	}
}
