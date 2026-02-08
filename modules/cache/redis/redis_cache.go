package redis_cache

import (
	"MythicStone/Interface"
	"MythicStone/modules/system/logger"
	"context"
	"fmt"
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
	logger Interface.Logger
}

// Get implements Cache.
func (r *RedisCache) Get(key string) ([]byte, error) {
	cmd := r.client.Get(context.Background(), key)
	r.logger.Debugf("trying to get key [%s] from redis ", key)
	if err := cmd.Err(); err != nil {
		return nil, err
	}
	return cmd.Bytes()
}

func (r *RedisCache) Delete(key string) error {
	if key == "" {
		return nil // No key to delete
	}
	r.logger.Debugf("Deleting key: %s", key)
	cmd := r.client.Del(context.Background(), key)
	if cmd.Err() != nil {
		logger.GetLoggerByName("cache").Errorf("Failed to delete key %s: %v", key, cmd.Err())
		return cmd.Err()
	}
	return nil
}

// MGet implements Cache.
func (r *RedisCache) MGet(keys ...string) (map[string][]byte, error) {
	if len(keys) == 0 {
		return map[string][]byte{}, nil
	}
	values, err := r.client.MGet(context.Background(), keys...).Result()
	if err != nil {
		return nil, err
	}
	results := make(map[string][]byte, len(keys))
	for i, raw := range values {
		if raw == nil {
			continue
		}
		key := keys[i]
		switch v := raw.(type) {
		case []byte:
			results[key] = v
		case string:
			results[key] = []byte(v)
		default:
			return nil, fmt.Errorf("unexpected redis value type %T for key %s", raw, key)
		}
	}
	return results, nil
}

// MSet implements Cache.
func (r *RedisCache) MSet(items map[string][]byte, ttl time.Duration) error {
	r.logger.Debugf("Setting multiple keys in Redis with TTL: %s", ttl)
	/*	args := make([]interface{}, 0, len(items)*2)
		for k, v := range items {
			args = append(args, k, v)
		}

		cmd := r.client.MSet(context.Background(), args, ttl)
		return cmd.Err()*/
	// temp using pipeline to set multiple keys
	pipe := r.client.Pipeline()
	ctx := context.Background()
	for k, v := range items {
		pipe.Set(ctx, k, v, ttl)
	}
	_, err := pipe.Exec(ctx)
	r.logger.Debugf("Executed MSet in Redis with %d items", len(items))
	return err
}

// Set implements Cache.
func (r *RedisCache) Set(key string, value []byte, ttl time.Duration) error {
	// if key not set, means this data should not be cached in local storages
	// just skip
	if key == "" {
		return nil // No key to set
	}
	r.logger.Debugf("Redis Setting key: %s with TTL: %s", key, ttl)
	cmd := r.client.Set(context.Background(), key, value, ttl)

	return cmd.Err()
}

func (r *RedisCache) Index() int {
	return viper.GetInt("cache.redis.index")
}
func (r *RedisCache) Type() string {
	return "redis"
}
func Redis() *RedisCache {
	if !viper.GetBool("cache.redis.enable") {
		logger.GetLoggerByName("redis").Info("Redis cache is not enabled")
		return nil
	}
	redisopts := &redis.Options{
		Addr: viper.GetString("cache.redis.host") + ":" + viper.GetString("cache.redis.port"),
		/*Password: viper.GetString("cache.redis.password"),*/
		DB: viper.GetInt("cache.redis.db"),
	}
	if viper.GetString("cache.redis.password") != "" {
		logger.GetLoggerByName("redis").Infof("Using Redis with password ")
		redisopts.Password = viper.GetString("cache.redis.password") // no password set
	}

	cli := redis.NewClient(redisopts)

	return &RedisCache{
		client: cli,
		logger: logger.GetLoggerByName("redis"),
	}
}
