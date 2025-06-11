package model

/*
a suuuuuuuuper waste disk space. it will record every period rating of every role.
RecordRating will increase about 1M data each week
but RecordDungeon will increase about 8M~16M data each week
*/

// RatingHistory RecordRating stores the rating of a role for a specific period.
// Each record is uniquely identified by the combination of RoleId and Period.
type RatingHistory struct {
	RoleId int64   `json:"role_id" gorm:"primaryKey;index"`
	Period int64   `json:"period" gorm:"primaryKey"`
	Rating float64 `json:"rating" gorm:"default:0"`
}

// BestDungeonHistory RecordDungeon stores information about a dungeon run for a role in a specific period.
// It includes details such as dungeon ID, duration, level, completion status, and timestamp.
type BestDungeonHistory struct {
	RoleId int `json:"role_id" gorm:"primaryKey;"`

	DungeonId         int   `json:"dungeon_id" gorm:"primaryKey;index:idx_dungeon_period"`
	Finished          bool  `json:"finish" gorm:"primaryKey;default:false"`
	Duration          int   `json:"duration" gorm:"default:0"`
	Level             int   `json:"level" gorm:"default:0"`
	CompleteTimeStamp int64 `json:"complete_time_stamp" gorm:"default:0"`
	Member1           int
	Member2           int
	Member3           int
	Member4           int

	Affix1 int
	Affix2 int
	Affix3 int

	Rating float64 `json:"rating" gorm:"default:0"` // rating of this dungeon run
}

type AffixDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Asset       string `json:"asset"`
}
type BestDungeonHistoryDTO struct {
	Name              string     `json:"name" gorm:"primaryKey;"`
	Finished          bool       `json:"finish" gorm:"primaryKey;default:false"`
	Duration          int        `json:"duration" gorm:"default:0"`
	Level             int        `json:"level" gorm:"default:0"`
	CompleteTimeStamp int64      `json:"complete_time_stamp" gorm:"default:0"`
	Rating            float64    `json:"rating" gorm:"default:0"` // rating of this dungeon run
	Affixes           []AffixDTO `json:"affixes"`
}

type DungeonPeriodHistory struct {
	RoleId            int     `gorm:"primaryKey;" json:"role_id"`
	Period            int     `gorm:"primaryKey;autoIncrement:false" json:"period"`
	DungeonId         int     `gorm:"primaryKey;index:idx_dungeon_period" json:"dungeon_id"` // dungeon id
	Finished          bool    `gorm:"primaryKey;default:false" json:"finish"`                // whether the dungeon is finished
	CompleteTimeStamp int64   `json:"complete_time_stamp" gorm:"default:0"`
	Level             int     `json:"level" gorm:"default:0"`
	Duration          int     `json:"duration" gorm:"default:0"`
	Rating            float64 `json:"rating" gorm:"default:0"` // rating of this dungeon run
}

func (d *DungeonPeriodHistory) ToDTO() *DungeonPeriodHistoryDTO {
	return &DungeonPeriodHistoryDTO{
		Period:            d.Period,
		DungeonId:         d.DungeonId,
		Finished:          d.Finished,
		CompleteTimeStamp: d.CompleteTimeStamp,
		Level:             d.Level,
		Duration:          d.Duration,
		Rating:            int(d.Rating),
	}
}

type DungeonPeriodHistoryDTO struct {
	Period            int   `gorm:"primaryKey;autoIncrement:false" json:"period"`
	DungeonId         int   `gorm:"primaryKey;index:idx_dungeon_period" json:"dungeon_id"` // dungeon id
	Finished          bool  `gorm:"primaryKey;default:false" json:"finish"`                // whether the dungeon is finished
	CompleteTimeStamp int64 `json:"complete_time_stamp" gorm:"default:0"`
	Level             int   `json:"level" gorm:"default:0"`
	Duration          int   `json:"duration" gorm:"default:0"`
	Rating            int   `json:"rating" gorm:"default:0"` // rating of this dungeon run
}
