package dao

import "MythicStone/v2/model"

type Character struct {
	RoleId             int `json:"role_id"` // use this key as the primary key
	BNetId             int `json:"bnet_id"`
	Name               string
	Realm              string
	Level              int
	LastLoginTimestamp int64   `json:"last_login_timestamp"`
	AverageItemLevel   int     `json:"average_item_level"`
	EquippedItemLevel  int     `json:"equipped_item_level"`
	Token              string  `json:"token"`
	Allow              bool    `json:"allow"`
	Rating             float32 `json:"rating"`

	model.MySQLTag
	model.RedisTag
}
