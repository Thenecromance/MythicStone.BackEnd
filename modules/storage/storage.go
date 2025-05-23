package storage

import (
	"MythicStone/Interface"
	"MythicStone/modules/storage/cache"
	"MythicStone/modules/storage/cache/compressor"
	mysqlModule "MythicStone/modules/storage/database/mysql"
	"context"
	"time"
)

type UnifiedStorage struct {
	logger      Interface.Logger
	cache       []cache.Cache
	persistence Persistence

	encoding compressor.Compressor
	// queue       Queue
}

// BatchGet implements Storage.
func (u *UnifiedStorage) BatchGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	panic("unimplemented")
}

// BatchSet implements Storage.
func (u *UnifiedStorage) BatchSet(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	panic("unimplemented")
}

// Delete implements Storage.
func (u *UnifiedStorage) Delete(ctx context.Context, keys ...string) error {
	panic("unimplemented")
}

// Get implements Storage.
func (u *UnifiedStorage) Get(ctx context.Context, key string, out interface{}) error {
	panic("unimplemented")
}

// Set implements Storage.
func (u *UnifiedStorage) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	buf, err := u.encoding.Marshal(value)
	if err != nil {
		return err
	}
	// local storage
	for _, c := range u.cache {
		if err := c.Set(key, buf, ttl); err != nil {
			return err
		}
	}

	// persistence
	go func() {
		if u.persistence != nil {
			if err := u.persistence.Save(ctx, value); err != nil {
				return
			}
		}
	}()

	return nil
}

func (u *UnifiedStorage) Migrate(obj interface{}) error {
	return u.persistence.Migrate(obj)
}

func New(logger Interface.Logger, compress compressor.Compressor) Storage {
	if compress == nil {
		compress = compressor.MsgPackCompressor{}
	}

	s := &UnifiedStorage{
		logger:   logger,
		cache:    make([]cache.Cache, 2),
		encoding: compress,
	}

	if memory := cache.Memory(); memory != nil {
		s.cache[memory.Index()] = memory
	}

	if redis := cache.Redis(); redis != nil {
		s.cache[redis.Index()] = redis
	}
	s.persistence = mysqlModule.New()
	return s
}
