package storage

import (
	"context"
	"time"
)

type Storage interface {
	Get(ctx context.Context, key string, out interface{}) error
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	BatchGet(ctx context.Context, keys []string) (map[string][]byte, error)
	BatchSet(ctx context.Context, items map[string]interface{}, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error

	Migrate(obj interface{}) error
}

// 缓存接口
type Cache interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte, ttl time.Duration) error
	MGet(keys ...string) (map[string][]byte, error)
	MSet(items map[string][]byte, ttl time.Duration) error
}

// 持久化接口
type Persistence interface {
	Save(ctx context.Context, value any) error
	Get(ctx context.Context, out any) error
	Delete(ctx context.Context, target any) error
	Exists(ctx context.Context, target any) (bool, error)

	BatchSet(ctx context.Context, items map[string]interface{}, ttl time.Duration) error
	BatchGet(ctx context.Context, keys []string) (map[string][]byte, error)
	BatchDelete(ctx context.Context, keys ...string) error

	Migrate(obj interface{}) error
}
