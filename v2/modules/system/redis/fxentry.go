//go:build fx

package redisModule

import (
	zapModule "MythicStone/v2/modules/system/zap"
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle, log *zapModule.Module) *redis.Client {
	cli := redis.NewClient(&redis.Options{
		Addr:       viper.GetString("redis.host") + ":" + viper.GetString("redis.port"),
		Password:   viper.GetString("redis.password"),
		DB:         viper.GetInt("redis.db"),
		MaxRetries: viper.GetInt("redis.max_retries"),
	})

	logger := log.SugaredLogger()
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting Redis module...")
			cmd := cli.Ping(ctx)
			if err := cmd.Err(); err != nil {
				logger.Error("Redis ping failed: ", err)
				return err
			}
			logger.Info("Redis connected successfully")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Stopping Redis module...")
			if err := cli.Close(); err != nil {
				logger.Error("Failed to close Redis client: ", err)
				return err
			}
			logger.Info("Redis module stopped")
			return nil
		},
	})

	return cli
}
