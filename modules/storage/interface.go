package storage

import (
	"context"
	"time"
)

type Storage interface {
	Get(ctx context.Context, key string, out interface{}) error
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	BatchSet(ctx context.Context, items []any, ttl time.Duration) error

	Delete(ctx context.Context, objs ...string) error

	Migrate(obj interface{}) error

	GetDB() any
	FlushCache(ctx context.Context, key string, value interface{}, ttl time.Duration) error
}
