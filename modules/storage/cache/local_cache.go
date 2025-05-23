package cache

import (
	"MythicStone/modules/storage/cache/compressor"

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
	viper.SetDefault("cache.memory.db", 0)
}

type MemoryCache struct {
	cache      *ristretto.Cache[string, []byte]
	compressor compressor.Compressor
}

func Memory() *MemoryCache {
	return MemoryWithCompressor(nil)
}

func MemoryWithCompressor(compress compressor.Compressor) *MemoryCache {
	if compress == nil {
		compress = compressor.JsonCompressor{}
	}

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
		cache:      cache,
		compressor: compress,
	}
}

func (m *MemoryCache) Index() int {
	return viper.GetInt("cache.memory.index")
}
