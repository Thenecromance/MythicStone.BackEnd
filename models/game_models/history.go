package game_models

type SeasonRating struct {
	BNetID   int `gorm:"primaryKey;autoIncrement:false;"`
	SeasonID int `gorm:"primaryKey;autoIncrement:false;"`
	Rating   int
}

type SeasonTopDungeon struct {
	BNetID    int `gorm:"primaryKey;autoIncrement:false;"`
	SeasonID  int `gorm:"primaryKey;autoIncrement:false;"`
	DungeonID int `gorm:"primaryKey;autoIncrement:false;"`
	ClearTime int64
	Level     int
}
