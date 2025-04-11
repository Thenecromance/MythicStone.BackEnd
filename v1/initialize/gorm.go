package initialize

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/migrator"
	"MythicStone/v1/model/wow"
	"MythicStone/v1/model/wow/dungeonModel"
	"MythicStone/v1/model/wowopModel"
	"MythicStone/v1/utils/log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func gormInit() (err error) {
	dsn := global.Setting.SQL.Username + ":" + global.Setting.SQL.Password + "@tcp(" + global.Setting.SQL.Host + ":" + global.Setting.SQL.Port + ")/" + global.Setting.SQL.DbName + "?charset=utf8mb4&parseTime=True&loc=Local"
	log.Debug(dsn)
	global.DB, err = gorm.Open(mysql.New(mysql.Config{
		DSN:                       dsn,                                          // data source name
		DefaultStringSize:         global.Setting.SQL.DefaultStringSize,         // default size for string fields
		DisableDatetimePrecision:  global.Setting.SQL.DisableDatetimePrecision,  // disable datetime precision, which not supported before MySQL 5.6
		DontSupportRenameIndex:    global.Setting.SQL.DontSupportRenameIndex,    // drop & create when rename index, rename index not supported before MySQL 5.7, MariaDB
		DontSupportRenameColumn:   global.Setting.SQL.DontSupportRenameColumn,   // `change` when rename column, rename column not supported before MySQL 8, MariaDB
		SkipInitializeWithVersion: global.Setting.SQL.SkipInitializeWithVersion, // auto configure based on currently MySQL version
	}), &gorm.Config{
		CreateBatchSize: 1000,
	})

	if err != nil {
		return err
	}

	return
}

func migration() {
	err := migrator.Migrate(global.DB)
	err = global.DB.AutoMigrate(

		&wowopModel.DungeonSpecPerformance{},

		// blacklist
		&wow.SuspendedPlayer{},

		// Dungoen data
		&dungeonModel.DungeonDetail{},
	)
	if err != nil {
		log.Error(err)
	}
}
