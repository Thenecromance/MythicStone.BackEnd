package model

import (
	"MythicStone/models"
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DungeonData struct {
	Name           string `json:"name,omitempty" `
	Id             int    `json:"id,omitempty" gorm:"primaryKey;unique"`
	MapId          int    `json:"map_id,omitempty"`
	DungeonId      int    `json:"dungeon_id,omitempty"`
	Upgrade1       int    `json:"upgrade_1,omitempty"` // seconds
	Upgrade2       int    `json:"upgrade_2,omitempty"` // seconds
	Upgrade3       int    `json:"upgrade_3,omitempty"` // seconds
	IsTracked      bool   `json:"-"`                   // if true, means this is current season's M+ dungeon
	Asset          string `json:"assets,omitempty"`    // json string
	Description    string `json:"description,omitempty"`
	models.SqlBase `json:"-"`
}

type DungeonDTO struct {
	Name        string `json:"name,omitempty" `
	Upgrade     []int  `json:"upgrade,omitempty"` // seconds
	IsTracked   bool   `json:"is_tracked"`        // if true, means this is current season's M+ dungeon
	Asset       string `json:"assets,omitempty"`  // json string
	Description string `json:"description,omitempty"`
}

/*
   Redis support
*/

func (d *DungeonData) Key() string {
	return fmt.Sprintf("%s-%d", d.Name, d.Id)
}

func (d *DungeonData) Value() any {
	return d
}

/*
   Dao support
*/

func (d *DungeonData) Store(ctx context.Context, db *gorm.DB) error {
	return db.Model(d).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(d).Error
}
func (d *DungeonData) Get(ctx context.Context, db *gorm.DB) error {
	return db.First(d, d).Error
}
func (d *DungeonData) Update(ctx context.Context, db *gorm.DB) error {
	return db.Model(d).Updates(d).Error

}
func (d *DungeonData) Delete(ctx context.Context, db *gorm.DB) error {
	return db.Delete(d).Error

}
func (d *DungeonData) Exists(ctx context.Context, db *gorm.DB) bool {
	return db.First(d, d).RowsAffected > 0
}

func (d *DungeonData) ToDTO() *DungeonDTO {
	return &DungeonDTO{
		Name:        d.Name,
		Upgrade:     []int{d.Upgrade1, d.Upgrade2, d.Upgrade3},
		IsTracked:   d.IsTracked,
		Asset:       d.Asset,
		Description: d.Description,
	}
}
