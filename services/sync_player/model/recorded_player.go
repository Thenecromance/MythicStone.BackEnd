package model

import "MythicStone/models"

const (
	NotInDB         = iota // means this record is new to the database
	UpdateDBData           // means this record is already in the database and needs to be updated
	UpdateByRequest        // means this record is already in the database and needs to be updated by request

)

type PendingToSync struct {
	// player name
	Name string `json:"name" gorm:"primaryKey;index"`
	// player realm
	Server string `json:"server" gorm:"primaryKey;index"`
	RoleId int
	State  int `json:"state" gorm:"index"`

	models.SqlBase
}
