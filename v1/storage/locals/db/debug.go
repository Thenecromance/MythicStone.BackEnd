package db

import (
	"MythicStone/v1/utils/log"
	"errors"
	"gorm.io/gorm"
)

func Debug(msg string, tx *gorm.DB) {
	result :=
		tx
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		log.Info("Record not found")
	} else if result.Error != nil {
		log.Error(result.Error)
	} else {
		log.Debug(msg+" Rows affected: ", result.RowsAffected)
	}
}
