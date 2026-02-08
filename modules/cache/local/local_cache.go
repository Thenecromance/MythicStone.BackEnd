package mem_cache

import (
	"MythicStone/modules/system/logger"
	"context"
	"fmt"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/spf13/viper"
)

func init() {
	memoryConfig()
}

func memoryConfig() {
	viper.SetDefault("cache.memory.index", 0)
	viper.SetDefault("cache.memory.enable", false)
	viper.SetDefault("cache.memory.counters", 1e7)
	viper.SetDefault("cache.memory.max_size", 500*1024*1024)
	viper.SetDefault("cache.memory.buffer_items", 64)

}

type MemoryCache struct {
	cache *ristretto.Cache[string, []byte]
}

// Get implements Cache.
func (m *MemoryCache) Get(key string) ([]byte, error) {
	logger.GetLoggerByName("cache").Debugf("MemoryCache trying Get key: %s", key)
	m.cache.Get(key)
	if value, ok := m.cache.Get(key); ok {
		logger.GetLoggerByName("cache").Debugf("MemoryCache found key: %s, value: %s", key, value)
		return value, nil
	}
	logger.GetLoggerByName("cache").Debugf("MemoryCache key not found: %s", key)
	return nil, fmt.Errorf("key %s not found", key)
}
func (m *MemoryCache) Delete(key string) error {
	if key == "" {
		return nil
	}
	logger.GetLoggerByName("cache").Debugf("MemoryCache trying Delete key: %s", key)

	m.cache.Del(key)
	logger.GetLoggerByName("cache").Debugf("MemoryCache deleted key: %s", key)
	return nil
}

// MGet implements Cache.
func (m *MemoryCache) MGet(keys ...string) (map[string][]byte, error) {
	results := make(map[string][]byte, len(keys))
	for _, key := range keys {
		if key == "" {
			continue
		}
		if value, ok := m.cache.Get(key); ok {
			results[key] = value
		}
	}
	return results, nil
}

// MSet implements Cache.
func (m *MemoryCache) MSet(items map[string][]byte, ttl time.Duration) error {
	for key, value := range items {
		//logger.GetLoggerByName("cache").Debugf("MemoryCache trying MSet key: %s, value: %s", key, value)
		if !m.cache.SetWithTTL(key, value, 0, ttl) {
			return fmt.Errorf("failed to set key %s, origin buf is : %s", key, value)
		}
	}
	return nil
}

// Set implements Cache.
func (m *MemoryCache) Set(key string, value []byte, ttl time.Duration) error {
	if key == "" {
		return nil
	}
	logger.GetLoggerByName("cache").Debugf("MemoryCache trying Set key: %s, value: %s", key, value)
	if !m.cache.SetWithTTL(key, value, 0, ttl) {
		return fmt.Errorf("failed to set key %s, origin buf is : %s", key, value)
	}
	return nil
}

func Memory() *MemoryCache {
	if !viper.GetBool("cache.memory.enable") {
		logger.GetLoggerByName("cache").Info("Memory cache is not enabled")
		return nil
	}
	logger.GetLoggerByName("cache").Info("Memory cache is loaded")
	cache, err := ristretto.NewCache(&ristretto.Config[string, []byte]{
		NumCounters: viper.GetInt64("cache.memory.counters"), // 10 million keys
		MaxCost:     viper.GetInt64("cache.memory.max_size"), // 500MB
		BufferItems: viper.GetInt64("cache.memory.buffer_items"),
		Cost: func(value []byte) int64 {
			return int64(len(value))
		},
	})
	if err != nil {
		return nil
	}

	return &MemoryCache{
		cache: cache,
	}
}

func (m *MemoryCache) Index() int {
	return viper.GetInt("cache.memory.index")
}

func (m *MemoryCache) Type() string {
	return "ristretto.memory"
}

func (m *MemoryCache) onStart(ctx context.Context) error {
	logger.GetLoggerByName("cache").Info("Memory cache is starting")
	if m.cache == nil {
		return fmt.Errorf("memory cache is not initialized")
	}
	return nil
}
func (m *MemoryCache) onStop(ctx context.Context) error {
	logger.GetLoggerByName("cache").Info("Memory cache is stopping")
	if m.cache != nil {
		m.cache.Close()
	}
	return nil
}
