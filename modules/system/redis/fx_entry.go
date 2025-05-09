package redisModule

import (
	"MythicStone/global"
	zapModule "MythicStone/modules/system/zap"
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle, log *zapModule.Module) *redis.Client {
	cli := redis.NewClient(&redis.Options{
		Addr:       viper.GetString("db.redis.host") + ":" + viper.GetString("db.redis.port"),
		Password:   viper.GetString("db.redis.password"),
		DB:         viper.GetInt("db.redis.db"),
		MaxRetries: viper.GetInt("db.redis.max_retries"),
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
