package redis_cache

import (
	"MythicStone/modules/system/logger"
	"context"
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
	cmd := r.client.Get(context.Background(), key)
	logger.GetLoggerByName("redis").Debugf("trying to get key:%s from redis ", key)
	if cmd.Err() != nil {
		if cmd.Err() == redis.Nil {
			logger.GetLoggerByName("redis").Debugf("Key %s does not exist in Redis", key)
			return nil, nil // Key does not exist
		}
		return nil, cmd.Err() // Return the error if any other error occurs
	}
	return cmd.Bytes()
}

func (r *RedisCache) Delete(key string) error {
	if key == "" {
		return nil // No key to delete
	}
	logger.GetLoggerByName("cache").Debugf("Deleting key: %s", key)
	cmd := r.client.Del(context.Background(), key)
	if cmd.Err() != nil {
		logger.GetLoggerByName("cache").Errorf("Failed to delete key %s: %v", key, cmd.Err())
		return cmd.Err()
	}
	return nil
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
	if key == "" {
		return nil // No key to set
	}
	logger.GetLoggerByName("cache").Debugf("Setting key: %s with TTL: %s", key, ttl)
	cmd := r.client.Set(context.Background(), key, value, ttl)
	return cmd.Err()
}

func (r *RedisCache) Index() int {
	return viper.GetInt("cache.redis.index")
}

func Redis() *RedisCache {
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
