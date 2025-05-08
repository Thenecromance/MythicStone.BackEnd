package models

import (
	"context"
	"gorm.io/gorm"
)

// if object contain this tag struct , means this object is a mysql models
// and will be auto created and updated by gorm

type SqlBase struct {
	DAO     `json:"-" gorm:"-" redis:"-"`
	Created int64 `json:"-" gorm:"autoCreateTime:milli" redis:"-"`
	Updated int64 `json:"-" gorm:"autoUpdateTime:milli" redis:"-"`
}

type DAO interface {
	Store(ctx context.Context, db *gorm.DB) error
	Get(ctx context.Context, db *gorm.DB) error
	Update(ctx context.Context, db *gorm.DB) error
	Delete(ctx context.Context, db *gorm.DB) error
	Exists(ctx context.Context, db *gorm.DB) bool
}

type RedisTag interface {
	Key() string
	Value() any // just return what you want to store in redis

}

func Is[T any](obj any) bool {
	_, ok := obj.(T)
	return ok
}

func To[T any](obj any) T {
	if obj == nil {
		return *new(T)
	}
	if v, ok := obj.(T); ok {
		return v
	}
	return *new(T)
}
