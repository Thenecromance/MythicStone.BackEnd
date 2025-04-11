package cache

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/playerModel"
	"context"
	"fmt"
)

const (
	tokenKey = "playerToken:"
)

func StorePlayerToken(token *playerModel.PlayerToken) {
	if token == nil {
		return
	}

	key := fmt.Sprintf("%s:%d", tokenKey, token.RoleID)
	global.Redis.HSet(context.Background(), key, token.Token)
}

func GetPlayerToken(roleID int) string {
	key := fmt.Sprintf("%s:%d", tokenKey, roleID)
	token, err := global.Redis.HGet(context.Background(), key, "token").Result()
	if err != nil {
		return ""
	}
	return token
}
