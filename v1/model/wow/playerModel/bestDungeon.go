package playerModel

import "MythicStone/v1/model"

type BestDungeon struct {
	RoleID            int     `json:"role_id" gorm:"primaryKey"`
	DungeonId         int     `json:"dungeon_id"  gorm:"primaryKey"`
	IsCompleted       bool    `json:"is_completed" gorm:"primaryKey"`
	Season            int     `json:"season"`
	CompleteTimeStamp int64   `json:"completed_timestamp"`
	Duration          int     `json:"duration"` // seconds
	KeystoneLevel     int     `json:"keystone_level"`
	Rating            float32 `json:"rating"`
}

type PeriodBestDungeon struct {
	BestDungeon
	Period int `json:"period" gorm:"primaryKey"`
	model.Timer
}

type ThisWeekDungeonSummary struct {
	RoleID int `json:"role_id"`
	ThisWeekDungeonSummaryBase
}

type ThisWeekDungeonSummaryBase struct {
	Period   int           `json:"period"`
	Season   int           `json:"season"`
	Dungeons []BestDungeon `json:"dungeons"`
}
