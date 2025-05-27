package model

import (
	"MythicStone/models"
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PendingToSync struct {
	// player name
	Name string `json:"name" gorm:"primaryKey;index"`
	// player realm
	Server string `json:"server" gorm:"primaryKey;index"`

	BnetId int `json:"b_net_id" gorm:"index:idx_bnet_realm"` // bnet id, can be nil
	RoleId int `json:"role_id" gorm:"unique"`                // role id, can be nil

	JobsIndex int `json:"jobs_index"` // index of the job, can be nil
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
