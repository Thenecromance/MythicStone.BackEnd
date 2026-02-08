//go:build gin || dev

package jwtModule

import (
	"MythicStone/models/sys_models"
	"MythicStone/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func (m *Module) handler(c *gin.Context) {
	token, err := jwt.Parse(c.GetHeader("Authorization"), func(token *jwt.Token) (interface{}, error) {
		return m.key, nil
	})
	if err != nil {
		c.JSON(401, gin.H{"error": "invalid token"})
		c.Abort()
		return
	}

	if token.Valid {
		// c.Set(ContextKey.UserID, token.Claims.(jwt.MapClaims)["userID"])
		c.Next()
	} else {
		c.JSON(401, gin.H{"error": "invalid token"})
		c.Abort()
		return
	}
}
func (m *Module) MiddleWare() *sys_models.MiddleWare {
	return &sys_models.MiddleWare{
		Name:        "jwt",
		Handler:     utils.NameOfFunction(m.handler),
		HandlerFunc: m.handler,
	}
}
