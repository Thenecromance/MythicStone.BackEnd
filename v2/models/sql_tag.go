package models

import "gorm.io/gorm/clause"

// if object contain this tag struct , means this object is a mysql models
// and will be auto created and updated by gorm
type SqlTag interface {
}
type SqlBase struct {
	SqlTag  `json:"-" gorm:"-" redis:"-"`
	Created int64 `json:"-" gorm:"autoCreateTime:milli" redis:"-"`
	Updated int64 `json:"-" gorm:"autoUpdateTime:milli" redis:"-"`
}

type SQLAdvanced interface {
	Conflict() clause.OnConflict
}

type RedisTag interface {
	Key() string
	Value() any // just return what you want to store in redis
}
