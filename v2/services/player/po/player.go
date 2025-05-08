package dao

import (
	"MythicStone/v2/models"
	"gorm.io/gorm/clause"
)

type Character struct {
	RoleId             int     `json:"role_id,omitempty" gorm:"primaryKey;unique"`
	BNetId             int     `json:"b_net_id,omitempty" gorm:"index:idx_bnet_realm"`
	Name               string  `json:"name,omitempty" gorm:"index"`
	Realm              string  `json:"realm,omitempty" gorm:"index:idx_bnet_realm"`
	Level              int     `json:"level,omitempty" gorm:"default:1"`
	LastLoginTimestamp int64   `json:"last_login_timestamp,omitempty" `
	AverageItemLevel   int     `json:"average_item_level,omitempty" `
	EquippedItemLevel  int     `json:"equipped_item_level,omitempty" `
	Token              string  `json:"-" gorm:"index"`
	Allow              bool    `json:"allow,omitempty" `
	Rating             float32 `json:"rating,omitempty" `

	models.SqlBase

	models.RedisTag `json:"-" gorm:"-"`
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
