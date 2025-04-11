package locals

import (
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals/cache"
	"MythicStone/v1/storage/locals/db"
)

// -------------------- PlayerToken --------------------

func StorePlayerToken(token *playerModel.PlayerToken) {
	if token == nil {
		cache.StorePlayerToken(token)
	}
	db.StorePlayerToken(token)
}

func GetPlayerToken(roleID int) string {
	if token := cache.GetPlayerToken(roleID); token != "" {
		return token
	}

	if token := db.GetPlayerToken(roleID); token.RoleID != 0 {
		return token.Token
	}
	return ""
}
