package redisModule

import "github.com/spf13/viper"

func DefaultConfig() {
	viper.SetDefault("db.redis.host", "localhost")
	viper.SetDefault("db.redis.port", 6379)
	viper.SetDefault("db.redis.password", "")
	viper.SetDefault("db.redis.db", 0)
	viper.SetDefault("db.redis.max_retries", 0)
}
