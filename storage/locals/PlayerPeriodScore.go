package locals

import (
	"MythicStone/model/wow/playerModel"
	"MythicStone/storage/locals/db"
)

func StorePlayerPeriodBestScore(score []*playerModel.PeriodBestDungeon) {
	db.StorePlayerPeriodBestDungeon(score)
}

func GetPlayerThisWeeBestScore(roleID int) []*playerModel.PeriodBestDungeon {
	return db.GetPlayerPeriodBestDungeon(roleID)
}
