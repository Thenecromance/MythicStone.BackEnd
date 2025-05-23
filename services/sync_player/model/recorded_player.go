package model

import (
	"MythicStone/models"
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	NotInDB         = iota // means this record is new to the database
	UpdateDBData           // means this record is already in the database and needs to be updated
	UpdateByRequest        // means this record is already in the database and needs to be updated by request

)

type PendingToSync struct {
	// player name
	Name string `json:"name" gorm:"primaryKey;index"`
	// player realm
	Server string `json:"server" gorm:"primaryKey;index"`
	State  int    `json:"state" gorm:"index"`

	models.SqlBase
}

func (p *PendingToSync) Store(ctx context.Context, db *gorm.DB) error {
	return db.Model(p).Clauses(clause.OnConflict{
		UpdateAll: false,
	}).Create(p).Error
}
func (p *PendingToSync) Get(ctx context.Context, db *gorm.DB) error {
	return db.First(p, p).Error
}
func (p *PendingToSync) Update(ctx context.Context, db *gorm.DB) error {
	return db.Model(p).Updates(p).Error
}
func (p *PendingToSync) Delete(ctx context.Context, db *gorm.DB) error {
	return db.Delete(p).Error
}
func (p *PendingToSync) Exists(ctx context.Context, db *gorm.DB) bool {
	return db.First(p, p).RowsAffected > 0
}
