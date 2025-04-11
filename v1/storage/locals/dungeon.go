package locals

import (
	"MythicStone/v1/model/wow/dungeonModel"
	"MythicStone/v1/storage/locals/db"
)

func StoreDungeonDetails(detail []*dungeonModel.DungeonDetail) {
	db.StoreDungeonDetails(detail)
}

func GetDungeonList() []*dungeonModel.DungeonDetail {
	return db.GetDungeonList()
}
