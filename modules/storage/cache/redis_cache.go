package cache

import (
	"MythicStone/modules/storage/cache/compressor"
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

func init() {
	redisConfig()
}

func redisConfig() {
	viper.SetDefault("cache.redis.index", 1)
	viper.SetDefault("cache.redis.enable", false)
	viper.SetDefault("cache.redis.host", "localhost")
	viper.SetDefault("cache.redis.port", 6379)
	viper.SetDefault("cache.redis.password", "")
	viper.SetDefault("cache.redis.db", 0)
}

type RedisCache struct {
	compressor compressor.Compressor
	client     *redis.Client
	prefix     string
}

func (r *RedisCache) Enable() bool {
	return viper.GetBool("cache.redis.enable")
}
func (r *RedisCache) Index() int {
	return viper.GetInt("cache.redis.index")
}

func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	return r.client.Get(ctx, r.prefix+key).Bytes()
}

func Redis() *RedisCache {
	return RedisWithCompress(nil)
}

func RedisWithCompress(compress compressor.Compressor) *RedisCache {
	if compress == nil {
		compress = compressor.JsonCompressor{}
	}
	if !viper.GetBool("cache.redis.enable") {
		return nil
	}

	cli := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("cache.redis.host") + ":" + viper.GetString("cache.redis.port"),
		Password: viper.GetString("cache.redis.password"),
		DB:       viper.GetInt("cache.redis.db"),
	})

	return &RedisCache{
		compressor: compress,
		client:     cli,
		prefix:     viper.GetString("cache.redis.prefix"),
	}
}
