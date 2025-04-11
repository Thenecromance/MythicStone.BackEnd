package db

import (
	"MythicStone/v1/global"
	"MythicStone/v1/utils/log"
	"gorm.io/gorm/clause"
)

func SaveDungeonSpecPerformance(performance interface{}) {
	result := global.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "dungeon_id"}, {Name: "spec_id"}, {Name: "key_level"}},
		UpdateAll: true,
	}).Create(performance)

	if result.Error != nil {
		log.Error(result.Error)
	} else {
		log.Debug("parse dungeonService spec performance cost:", result.RowsAffected)
	}
}

func GetDungeonSpecPerformance(dungeonId, specId, keyLevel int) []interface{} {
	var result []interface{}
	global.DB.Where("dungeon_id = ? AND spec_id = ? AND key_level = ?", dungeonId, specId, keyLevel).Find(&result)
	return result
}

func GetSpecPerformanceInDungeonAndLevel(specId, keyLevel int) []interface{} {
	var result []interface{}
	global.DB.Where("spec_id = ? AND key_level = ?", specId, keyLevel).Find(&result)
	return result
}
