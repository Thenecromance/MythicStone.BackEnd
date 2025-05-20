package model

type RecordedPlayer struct {
	Name   string `json:"name" gorm:"primaryKey;index"`
	Server string `json:"server" gorm:"primaryKey;index"`
	RoleId int
	Level  int
	Valid  bool `gorm:"default:false"`
	Synced bool `gorm:"default:false"`
}
