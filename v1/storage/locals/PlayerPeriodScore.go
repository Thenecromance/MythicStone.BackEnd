package locals

import (
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals/db"
)

func StorePlayerPeriodBestScore(score []*playerModel.PeriodBestDungeon) {
	db.StorePlayerPeriodBestDungeon(score)
}

func GetPlayerThisWeeBestScore(roleID int) []*playerModel.PeriodBestDungeon {
	return db.GetPlayerPeriodBestDungeon(roleID)
}
