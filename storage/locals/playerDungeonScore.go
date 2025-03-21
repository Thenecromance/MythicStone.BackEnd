package locals

import (
	"MythicStone/model/wow/playerModel"
	"MythicStone/storage/locals/db"
)

func StorePlayerDungeonScore(score *playerModel.RoleDungeonScoreSummary) {
	if score == nil {
		return
	}
	db.SavePlayerDungeonScore(score)
}

func GetPlayerDungeonScore(name, slug string) *playerModel.RoleDungeonScoreSummary {
	if PlayerExists(name, slug) {
		if roleId := GetPlayerRoleID(name, slug); roleId == 0 {
			return nil
		} else {
			return db.GetPlayerDungeonScore(roleId)
		}
	}
	return nil
}
