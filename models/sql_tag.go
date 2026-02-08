package models

import (
	"context"
	"gorm.io/gorm"
)

// if object contain this tag struct , means this object is a mysql model
// and will be auto created and updated by gorm

type SqlBase struct {
	DAO     `json:"-" gorm:"-" redis:"-"`
	Created int64 `gorm:"autoCreateTime:milli" redis:"-"`
	Updated int64 `gorm:"autoUpdateTime:milli" redis:"-"`
}

type DAO interface {
	Store(ctx context.Context, db *gorm.DB) error
	Get(ctx context.Context, db *gorm.DB) error
	Update(ctx context.Context, db *gorm.DB) error
	Delete(ctx context.Context, db *gorm.DB) error
	Exists(ctx context.Context, db *gorm.DB) bool
}
