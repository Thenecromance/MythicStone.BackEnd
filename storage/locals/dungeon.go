package locals

import (
	"MythicStone/model/wow/dungeonModel"
	"MythicStone/storage/locals/db"
)

func StoreDungeonDetails(detail []*dungeonModel.DungeonDetail) {
	db.StoreDungeonDetails(detail)
}

func GetDungeonList() []*dungeonModel.DungeonDetail {
	return db.GetDungeonList()
}
