package model

import (
	"MythicStone/models"
	"context"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Dungeon struct {
	Name        string `json:"name,omitempty" `
	Id          int    `json:"id,omitempty" gorm:"primaryKey;unique"`
	MapId       int    `json:"map_id,omitempty"`
	DungeonId   int    `json:"dungeon_id,omitempty"`
	Upgrade1    int    `json:"upgrade_1,omitempty"`  // seconds
	Upgrade2    int    `json:"upgrade_2,omitempty"`  // seconds
	Upgrade3    int    `json:"upgrade_3,omitempty"`  // seconds
	IsTracked   bool   `json:"is_tracked,omitempty"` // if true, means this is current season's M+ dungeon
	Asset       string `json:"assets,omitempty"`     // json string
	Description string `json:"description,omitempty"`
	models.SqlBase
}

/*
   Redis support
*/

func (d *Dungeon) Key() string {
	return fmt.Sprintf("%s-%d", d.Name, d.Id)
}

func (d *Dungeon) Value() any {
	return d
}

/*
   Dao support
*/

func (d *Dungeon) Store(ctx context.Context, db *gorm.DB) error {
	return db.Model(d).Clauses(clause.OnConflict{
		UpdateAll: d.IsTracked, // just update if this is current season's M+ dungeon
	}).Create(d).Error
}
func (d *Dungeon) Get(ctx context.Context, db *gorm.DB) error {
	return db.First(d, d).Error
}
func (d *Dungeon) Update(ctx context.Context, db *gorm.DB) error {
	return db.Model(d).Updates(d).Error

}
func (d *Dungeon) Delete(ctx context.Context, db *gorm.DB) error {
	return db.Delete(d).Error

}
func (d *Dungeon) Exists(ctx context.Context, db *gorm.DB) bool {
	return db.First(d, d).RowsAffected > 0
}
