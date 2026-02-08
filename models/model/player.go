package model

import (
	"MythicStone/models"
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type Character struct {
	RoleId             int     `json:"role_id" gorm:"primaryKey;unique"`
	BNetId             int     `json:"b_net_id" gorm:"index:idx_bnet_realm"`
	Name               string  `json:"name" gorm:"index"`
	Realm              string  `json:"realm" gorm:"index:idx_bnet_realm"`
	Level              int     `json:"level" gorm:"default:1"`
	LastLoginTimestamp int64   `json:"last_login_timestamp" `
	AverageItemLevel   int     `json:"average_item_level" `
	EquippedItemLevel  int     `json:"equipped_item_level" `
	Token              string  `json:"token" gorm:"index"`
	Allow              bool    `json:"allow"`
	Class              int     `json:"class"`
	Spec               int     `json:"spec"`
	Race               int     `json:"race"`
	Rating             float32 `json:"rating" `

	models.SqlBase
}

type CharacterDTO struct {
	Name               string  `json:"name" `
	Realm              string  `json:"realm"`
	Slug               string  `json:"slug" ` // slug is the lower case version of realm
	Level              int     `json:"level"`
	LastLoginTimestamp int64   `json:"last_login_timestamp" `
	AverageItemLevel   int     `json:"average_item_level" `
	EquippedItemLevel  int     `json:"equipped_item_level" `
	Allow              bool    `json:"allow" `
	Class              any     `json:"class"`
	Spec               any     `json:"spec"`
	Race               any     `json:"race"`
	Rating             float32 `json:"rating" `
	TopRating          float32 `json:"top_rating" `
}

func (c *Character) ToDTO() *CharacterDTO {
	return &CharacterDTO{
		Name:               c.Name,
		Realm:              c.Realm,
		Slug:               c.Realm, // slug is the lower case version of realm
		Level:              c.Level,
		LastLoginTimestamp: c.LastLoginTimestamp,
		AverageItemLevel:   c.AverageItemLevel,
		EquippedItemLevel:  c.EquippedItemLevel,
		Allow:              c.Allow,

		Rating:    c.Rating,
		TopRating: c.Rating, // just set the current role's rating as the top rating

		Class: c.Class,
		Spec:  c.Spec,
		Race:  c.Race,
	}
}

/*
   Redis support
*/

func (c *Character) Key() string {
	return "character:" + c.Name + "-" + c.Realm
}

func (c *Character) TTL() time.Duration {
	return time.Hour * 1 // temp store for 1 hour
}

func (c *Character) Value() any {
	return c
}

/*
   Dao support
*/

func (c *Character) Store(ctx context.Context, db *gorm.DB) error {
	return db.Model(c).Clauses(clause.OnConflict{
		UpdateAll: c.RoleId != 0 && c.BNetId != 0,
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

// --------------- gorm hook -----------------

// BeforeCreate is a GORM hook that runs before saving a Character. if role id and bnet id are not set, just don't let db ignore it
func (c *Character) BeforeCreate(tx *gorm.DB) (err error) {
	if c.RoleId == 0 || c.BNetId == 0 {
		return gorm.ErrInvalidData // Ensure RoleId and BNetId are set before creating
	}
	return nil
}

// BeforeSave is a GORM hook that runs before saving a Character. if role id and bnet id are not set, just don't let db ignore it
func (c *Character) BeforeSave(tx *gorm.DB) (err error) {
	if c.RoleId == 0 || c.BNetId == 0 {
		return gorm.ErrInvalidData // Ensure RoleId and BNetId are set before saving
	}
	return nil
}
