package locals

import (
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals/db"
)

// -------------------- BestScore --------------------

func StorePlayerBestScore(score *playerModel.BestScore) {
	db.StorePlayerBestScore(score)
}

func GetPlayerBestRating(bNetId int) *playerModel.BestScore {
	return db.GetPlayerBestScore(bNetId)
}

func StorePlayerPeriodBestDungeon(dungeon []*playerModel.PeriodBestDungeon) {
	db.StorePlayerPeriodBestDungeon(dungeon)
}
func GetPlayerPeriodBestDungeon(roleId int) []*playerModel.PeriodBestDungeon {
	return db.GetPlayerPeriodBestDungeon(roleId)
}
