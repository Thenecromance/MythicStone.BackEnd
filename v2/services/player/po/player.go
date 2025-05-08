package po

import (
	"MythicStone/v2/models"
	"context"
	"gorm.io/gorm"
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

/*
Dao suppport
*/

func (c *Character) Store(ctx context.Context, db *gorm.DB) error {
	return db.Model(c).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(c).Error
}
func (c *Character) Get(ctx context.Context, db *gorm.DB) error {
	return db.First(c, c).Error
}
func (c *Character) Update(ctx context.Context, db *gorm.DB) error {
	return db.Model(c).Updates(c).Error

}
func (c *Character) Delete(ctx context.Context, db *gorm.DB) error {
	return db.Delete(c).Error

}
func (c *Character) Exists(ctx context.Context, db *gorm.DB) bool {
	return db.First(c, c).RowsAffected > 0
}
