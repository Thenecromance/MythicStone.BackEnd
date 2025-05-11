package model

import "MythicStone/models"

const (
	Visitor = iota
	Member
	Modrator
	Administrator
	Owner
)

type User struct {
	ID        int `gorm:"primaryKey"`
	UserName  string
	PassWord  string
	Email     string
	UserLevel int

	models.SqlBase
}

func (u *User) ToDTO() *UserDTO {
	return &UserDTO{}
}
