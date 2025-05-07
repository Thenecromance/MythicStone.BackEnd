package playerService

import (
	"MythicStone/v1/Converters/ServerConverter"
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals/db"
	"MythicStone/v1/utils"
	"context"
	"time"
)

func checkTokenExpired(token playerModel.PlayerToken) string {
	if utils.IsTimeout(token.Updated, true, 8*time.Hour) {
		return ""
	}
	return token.Token
}

func getPlayerToken(ctx context.Context, name, server string) string {

	_, info := GetPlayerInfo(ctx, name, server)
	if info == nil {
		return ""
	}

	token := db.GetPlayerToken(info.RoleID)
	if token.Token == "" {
		return ""
	}

	if tokenStr := checkTokenExpired(token); tokenStr != "" {
		return tokenStr
	} else {
		_, info = UpdatePlayerInfo(ctx, name, ServerConverter.NameToSlug(server))
		return db.GetPlayerToken(info.RoleID).Token
	}
}
