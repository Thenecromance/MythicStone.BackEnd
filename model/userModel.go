package model

type User struct {
	ID          int    `json:"id" gorm:"primaryKey"`
	UUID        string `json:"uuid"`
	HasBeenUsed bool   `json:"has_been_used"`
	RoleLevel   int    `json:"role_level"`
}
