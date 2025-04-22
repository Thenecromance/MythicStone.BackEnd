package model

// if object contain this tag struct , means this object is a mysql model
// and will be auto created and updated by gorm

type MySQLTag struct {
	Created int64 `gorm:"autoCreateTime" redis:"-"`
	Updated int64 `gorm:"autoUpdateTime:milli" redis:"-"`
}

type RedisTag interface {
	Key() string
	Value() any // just return what you want to store in redis
}
