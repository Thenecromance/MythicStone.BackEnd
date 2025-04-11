package db

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/dungeonModel"
	"gorm.io/gorm/clause"
)

func StoreDungeonDetails(detail []*dungeonModel.DungeonDetail) {
	Debug("store dungeons' details:",
		global.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			UpdateAll: true}).Create(detail))

}

func GetDungeonList() []*dungeonModel.DungeonDetail {
	var list []*dungeonModel.DungeonDetail
	Debug("get dungeons' details", global.DB.Where("is_tracked = True").Find(&list))

	if len(list) == 0 {
		return nil
	}
	return list
}
