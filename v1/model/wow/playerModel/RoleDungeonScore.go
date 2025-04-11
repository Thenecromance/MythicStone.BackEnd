package playerModel

import "MythicStone/v1/model"

type RoleDungeonScore struct {
	RoleID int `json:"role_id" gorm:"primaryKey"`
	DungeonScore
}

type BestScore struct {
	BNetId int `json:"bnetId" gorm:"primaryKey"`
	BestScoreBase
	model.Timer
}

type BestScoreBase struct {
	Season int     `json:"season"`
	Rating float64 `json:"rating" gorm:"type:decimal(10,5)"`
}
