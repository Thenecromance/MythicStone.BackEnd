package storage

import (
	"context"
	"time"
)

type Storage interface {
	Get(ctx context.Context, key string, out interface{}) error
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	Delete(ctx context.Context, objs ...any) error

	Migrate(obj interface{}) error
}

// 缓存接口
type Cache interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte, ttl time.Duration) error
	MGet(keys ...string) (map[string][]byte, error)
	MSet(items map[string][]byte, ttl time.Duration) error
}
