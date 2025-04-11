package playerModel

import "MythicStone/v1/model"

type DungeonScore struct {
	DungeonScoreBase
	model.Timer
}

type DungeonScoreBase struct {
	DungeonId         int     `json:"dungeon_id"  gorm:"primaryKey"`
	Season            int     `json:"season"`
	CompleteTimeStamp int64   `json:"completed_timestamp"`
	Duration          int     `json:"duration"` // seconds
	IsCompleted       bool    `json:"is_completed" gorm:"primaryKey"`
	KeystoneLevel     int     `json:"keystone_level"`
	Rating            float32 `json:"rating"`
}
