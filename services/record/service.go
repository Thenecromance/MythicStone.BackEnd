// Path: record
package recordservice

import (
	"MythicStone/Interface"
	"MythicStone/modules/system/compressor"
	"MythicStone/services/player/model"
	"context"
	"github.com/dgraph-io/ristretto/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
	"unsafe"
)

type Service struct {
	logger Interface.Logger

	db    *gorm.DB
	redis *redis.Client
	cache *ristretto.Cache[string, model.Character]

	compressor Interface.Compressor
}

func (s *Service) onStart(ctx context.Context) error {
	go s.asyncCacheRecycle()

	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func (s *Service) initCache() {
	c, err := ristretto.NewCache(&ristretto.Config[string, model.Character]{
		Metrics:     true,
		NumCounters: 1e7,       // number of keys to track frequency of (10M).
		MaxCost:     500000000, // maximum cost of cache (500MB).
		BufferItems: 64,        // number of keys per Get buffer.
		Cost: func(value model.Character) int64 {
			return int64(unsafe.Sizeof(value))
		},
	})
	if err != nil {
		s.logger.Errorf("failed to create cache: %v", err)
		return
	}

	s.cache = c
}

func New() *Service {
	s := &Service{}
	s.compressor = compressor.MsgPackCompressor{}

	return s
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
	return s.compressor.Marshal(obj)
}
func (s *Service) decompressObject(data []byte, obj any) error {
	return s.compressor.Unmarshal(data, obj)
}

// =============================Redis=============================

func (s *Service) saveToMemory(key string, data any) {
	if err := s.cache.SetWithTTL(key, data, 0, 8*time.Hour); !err {
		s.logger.Errorf("failed to set cache: %v", err)
	}
}

func (s *Service) saveToRedis(key string, data any) {
	buf, err := s.compressObject(data)
	if err != nil {
		s.logger.Errorf("failed to compress object: %v", err)
		return
	}
	s.redis.Set(context.Background(), key, buf, 8*time.Hour)
}

func (s *Service) saveToSQL(data any) error {
	// todo : check if data is nil
	return s.db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Save(data).Error
}
