// Path: record
package recordservice

import (
	"MythicStone/Interface"
	"context"
	"github.com/dgraph-io/ristretto/v2"
	"github.com/redis/go-redis/v9"
	"github.com/vmihailenco/msgpack/v5"
	"gorm.io/gorm"
	"time"
)

type Service struct {
	logger Interface.Logger

	db    *gorm.DB
	redis *redis.Client
	cache *ristretto.Cache[string, int]
}

func (s *Service) onStart(ctx context.Context) error {
	go s.asyncCacheRecycle()

	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New() *Service {
	return &Service{}
}

func (s *Service) asyncCacheRecycle() {
	for {
		time.Sleep(5 * time.Minute)
		if s.cache.Metrics.CostAdded() > 90 {
			s.cache.Clear()
		}
	}
}

func (s *Service) compressObject(obj any) ([]byte, error) {
	return msgpack.Marshal(obj)
}
func (s *Service) decompressObject(data []byte, obj any) error {
	return msgpack.Unmarshal(data, obj)
}

// =============================Redis=============================

func (s *Service) saveToRedis(key string, data any) {
	buf, err := s.compressObject(data)
	if err != nil {
		s.logger.Errorf("failed to compress object: %v", err)
		return
	}
	s.redis.Set(context.Background(), key, buf, 8*time.Hour)
}
