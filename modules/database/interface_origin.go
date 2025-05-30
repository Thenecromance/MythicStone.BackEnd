package database

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type BasicPersistence interface {
	Save(ctx context.Context, value any) error
	Get(ctx context.Context, out any) error
	Delete(ctx context.Context, target any) error
	Exists(ctx context.Context, target any) (bool, error)

	BatchSet(ctx context.Context, items map[string]interface{}, ttl time.Duration) error
	BatchGet(ctx context.Context, keys []string) (map[string][]byte, error)
	BatchDelete(ctx context.Context, keys ...string) error

	Migrate(obj any) error
}

// 持久化接口
type Persistence interface {
	BasicPersistence
	GetDB() *gorm.DB
}
