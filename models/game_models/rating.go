package game_models

/*
a suuuuuuuuper waste disk space. it will record every period rating of every role.
RecordRating will increase about 1M data each week
but RecordDungeon will increase about 8M~16M data each week
*/

// RecordRating stores the rating of a role for a specific period.
// Each record is uniquely identified by the combination of RoleId and Period.
type RecordRating struct {
	RoleId int64   `json:"role_id" gorm:"primaryKey;unique"`
	Period int64   `json:"period" gorm:"primaryKey;autoIncrement:false"`
	Rating float64 `json:"rating" gorm:"default:0"`
}

// RecordDungeon stores information about a dungeon run for a role in a specific period.
// It includes details such as dungeon ID, duration, level, completion status, and timestamp.
type RecordDungeon struct {
	RoleId            int   `json:"role_id" gorm:"primaryKey;unique"`
	Period            int   `json:"period" gorm:"primaryKey;autoIncrement:false"`
	DungeonId         int   `json:"dungeon_id" gorm:"index:idx_dungeon_period"`
	Duration          int   `json:"duration" gorm:"default:0"`
	Level             int   `json:"level" gorm:"default:0"`
	Finish            bool  `json:"finish" gorm:"default:false"`
	CompleteTimeStamp int64 `json:"complete_time_stamp" gorm:"default:0"`
}
