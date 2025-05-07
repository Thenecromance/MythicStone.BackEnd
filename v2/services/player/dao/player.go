package dao

import (
	"MythicStone/v2/models"
	"gorm.io/gorm/clause"
)

type Character struct {
	RoleId             int     `json:"role_id,omitempty" gorm:"role_id" gorm:"unique"`
	BNetId             int     `json:"b_net_id,omitempty" gorm:"b_net_id" gorm:"index:idx_b_net_id"`
	Name               string  `json:"name,omitempty" gorm:"name"`
	Realm              string  `json:"realm,omitempty" gorm:"realm"`
	Level              int     `json:"level,omitempty" gorm:"level"`
	LastLoginTimestamp int64   `json:"last_login_timestamp,omitempty" gorm:"last_login_timestamp"`
	AverageItemLevel   int     `json:"average_item_level,omitempty" gorm:"average_item_level"`
	EquippedItemLevel  int     `json:"equipped_item_level,omitempty" gorm:"equipped_item_level"`
	Token              string  `json:"token,omitempty" gorm:"token"`
	Allow              bool    `json:"allow,omitempty" gorm:"allow"`
	Rating             float32 `json:"rating,omitempty" gorm:"rating"`
	models.SqlBase

	models.SQLAdvanced `json:"-" gorm:"-"`
	models.RedisTag    `json:"-" gorm:"-"`
}

func (c *Character) Key() string {
	return c.Name + "-" + c.Realm
}

func (c *Character) Value() any {
	return c
}

func (c *Character) Conflict() clause.OnConflict {
	return clause.OnConflict{
		DoNothing: false,
		//Columns:   []string{"role_id", "b_net_id", "name", "realm", "level", "last_login_timestamp", "average_item_level", "equipped_item_level", "token", "allow"},
	}
}
