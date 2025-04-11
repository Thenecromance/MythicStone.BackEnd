package MiddleWare

import (
	ContextKey "MythicStone/v1/global/Context"
	"MythicStone/v1/utils/log"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

var (
	key   *rsa.PrivateKey
	token *jwt.Token
)

func init() {
	/*	key, _ = jwt.ParseRSAPrivateKeyFromPEM(rand.Reader, 2048)
		t = jwt.New(jwt.SigningMethodRS256)*/
	key, _ = rsa.GenerateKey(rand.Reader, 2048)

	token = jwt.New(jwt.SigningMethodRS256)
}

func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := jwt.Parse(c.GetHeader("Authorization"), func(token *jwt.Token) (interface{}, error) {
			return key, nil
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

func SignToken(userID string) (string, error) {
	start := time.Now()
	defer func() {
		log.Infof("sign token took %s", time.Since(start))
	}()
	claims := token.Claims.(jwt.MapClaims)
	claims[ContextKey.UserID] = userID
	tokenString, err := token.SignedString(key)

	//log.Debug(key.PublicKey)

	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func Parse(t string) {
	j, _ := jwt.Parse(t, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			log.Errorf("Unexpected signing method: %v", token.Header["alg"])
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return key, nil
	})
	if claims, ok := j.Claims.(jwt.MapClaims); ok {
		fmt.Println(claims[ContextKey.UserID])
	}
}
