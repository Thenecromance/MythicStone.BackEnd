package migrator

import (
	"MythicStone/v1/model/wow/playerModel"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := playerMigration(db)

	return err
}

func playerMigration(db *gorm.DB) error {
	return db.AutoMigrate(
		&playerModel.PlayerInfo{},
		&playerModel.PlayerToken{},

		&playerModel.RoleDungeonScore{},

		&playerModel.BestScore{},
		&playerModel.PeriodBestDungeon{},
	)

}
