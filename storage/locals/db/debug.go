package db

import (
	"MythicStone/utils/log"
	"gorm.io/gorm"
)

func Debug(msg string, tx *gorm.DB) {
	result :=
		tx
	if result.Error != nil {
		log.Error(result.Error)
	} else {
		log.Debug(msg+" Rows affected: ", result.RowsAffected)
	}
}
