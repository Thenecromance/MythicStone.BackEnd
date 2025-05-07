package clientService

import (
	"MythicStone/v1/global"
	ContextKey "MythicStone/v1/global/Context"
	"MythicStone/v1/model"
	"MythicStone/v1/storage/locals"
	"MythicStone/v1/storage/locals/db"
	"MythicStone/v1/utils/log"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

var (
	key         *rsa.PrivateKey
	tokenSigner *jwt.Token
)

func createPlayerTokens() {

	if !global.DB.Migrator().HasTable(&model.User{}) {
		log.Info("first time create user table, and insert 1000 users")
		_ = global.DB.Migrator().CreateTable(&model.User{})
		global.DB.CreateInBatches(db.CreateBatchesUsers(1000), 1000)

		//log.Info("create default admin role user and system user")
		//// create default admin role user
		//role := models.User{
		//	UUID:        "admin",
		//	HasBeenUsed: true,
		//	RoleLevel:   7,
		//}
		//global.DB.Create(&role)
		//sys := models.User{
		//	UUID:        "Thenecromance",
		//	HasBeenUsed: true,
		//	RoleLevel:   10,
		//}
		//global.DB.Create(&sys)
	}

}

func Initialize() error {
	var err error
	log.Info("initialize client service...")

	log.Info("generate rsa key...")
	key, err = rsa.GenerateKey(rand.Reader, 2048)

	if err != nil {
		log.Errorf("generate rsa key failed: %v", err)
		return err
	}
	log.Info("generate rsa key done")
	log.Info("start to initialize jwt tokenSigner...")
	tokenSigner = jwt.New(jwt.SigningMethodRS256)

	createPlayerTokens()
	log.Info("initialize client service done")

	return nil
}

func MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		jwtToken := c.GetHeader("Authorization")

		if jwtToken == "" {
			log.Info("no token in header, try to get token from cookie")
			jwtToken, _ = c.Cookie("token")
		}

		if jwtToken == "" {

			c.JSON(401, gin.H{"error": "token not found"})
			c.Abort()
		}

		if len(jwtToken) < 7 || jwtToken[:7] != "Bearer " {
			c.JSON(401, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}
		jwtToken = jwtToken[7:] // remove "Bearer "

		parseByRsa := func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return &key.PublicKey, nil
		}

		token, err := jwt.Parse(jwtToken, parseByRsa) //jwt.WithExpirationRequired(),
		//jwt.WithIssuer("MythicStone"),

		if err != nil {
			log.Error(err)
			c.JSON(401, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		if token.Valid {
			uid := token.Claims.(jwt.MapClaims)["userID"].(string)
			user := locals.GetUser(uid)
			if user == nil {
				c.JSON(401, gin.H{"error": "invalid token"})
				c.Abort()
				return
			}
			c.Set(ContextKey.UserID, user)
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

	// if user doesn't in db, return error directly
	if locals.UserValid(userID) == false {
		return "", fmt.Errorf("invalid user")
	}

	// sign token
	claims := tokenSigner.Claims.(jwt.MapClaims)
	claims["userID"] = userID
	tokenString, err := tokenSigner.SignedString(key)

	if err != nil {
		log.Error(err)
		return "", err
	}
	return tokenString, nil
}

func RequestNewUID() (string, error) {

	uid := locals.ClientRequestNewUID()
	if uid == "" {
		return "", fmt.Errorf("system has reached the limit of user")
	}
	return uid, nil

}
