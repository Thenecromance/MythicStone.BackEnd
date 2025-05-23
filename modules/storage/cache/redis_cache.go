package cache

import (
	"MythicStone/modules/system/logger"
	"time"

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
	client *redis.Client
	prefix string
}

// Get implements Cache.
func (r *RedisCache) Get(key string) ([]byte, error) {
	panic("unimplemented")
}

// MGet implements Cache.
func (r *RedisCache) MGet(keys ...string) (map[string][]byte, error) {
	panic("unimplemented")
}

// MSet implements Cache.
func (r *RedisCache) MSet(items map[string][]byte, ttl time.Duration) error {
	panic("unimplemented")
}

// Set implements Cache.
func (r *RedisCache) Set(key string, value []byte, ttl time.Duration) error {
	panic("unimplemented")
}

func (r *RedisCache) Enable() bool {
	return viper.GetBool("cache.redis.enable")
}
func (r *RedisCache) Index() int {
	return viper.GetInt("cache.redis.index")
}

func Redis() Cache {
	if !viper.GetBool("cache.redis.enable") {
		logger.GetLoggerByName("cache").Info("Redis cache is not enabled")
		return nil
	}

	cli := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("cache.redis.host") + ":" + viper.GetString("cache.redis.port"),
		Password: viper.GetString("cache.redis.password"),
		DB:       viper.GetInt("cache.redis.db"),
	})

	return &RedisCache{

		client: cli,
		prefix: viper.GetString("cache.redis.prefix"),
	}
}
