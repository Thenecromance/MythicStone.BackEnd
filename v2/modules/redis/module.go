package redisModule

import (
	zapModule "MythicStone/v2/modules/zap"
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/fx"
)

func init() {
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.max_retries", 0)
}

// // Module represents the Redis module with its client and logger.
// type Module struct {
// 	// cli is the Redis client used to interact with the Redis server.
// 	cli *redis.Client
// 	// logger is used for logging messages with different severity levels.
// 	logger *zap.SugaredLogger
// }

// // startup initializes the Redis client and establishes a connection to the Redis server.
// // It retrieves configuration values from Viper and logs the connection status.
// // Returns an error if the connection fails.
// func (m *Module) startup(ctx context.Context) error {
// 	m.logger.Info("Starting Redis module...")
// 	defer m.logger.Info("Redis module started")

// 	host := viper.GetString("redis.host")
// 	port := viper.GetInt("redis.port")
// 	password := viper.GetString("redis.password")
// 	db := viper.GetInt("redis.db")

// 	m.cli = redis.NewClient(&redis.Options{
// 		Addr:       fmt.Sprintf("%s:%d", host, port),
// 		Password:   password,
// 		DB:         db,
// 		MaxRetries: viper.GetInt("redis.max_retries"),
// 	})

// 	cmd := m.cli.Ping(ctx)
// 	if err := cmd.Err(); err != nil {
// 		m.logger.Error("Redis ping failed: ", err)
// 		return err
// 	}
// 	m.logger.Info("Redis connected successfully")

// 	return nil
// }

// // stop gracefully closes the Redis client connection.
// // Logs the status of the shutdown process and returns an error if the closure fails.
// func (m *Module) stop(ctx context.Context) error {
// 	m.logger.Info("Stopping Redis module...")
// 	defer m.logger.Info("Redis module stopped")

// 	if err := m.cli.Close(); err != nil {
// 		m.logger.Error("Failed to close Redis client: ", err)
// 		return err
// 	}
// 	return nil
// }

// // Store saves an object in Redis with the specified key.
// // Uses the Redis SET command and logs any errors encountered.
// // Returns an error if the operation fails.
// func (m *Module) Store(key string, obj interface{}) error {
// 	ctx := context.Background()
// 	err := m.cli.Set(ctx, key, obj, 0).Err()
// 	if err != nil {
// 		m.logger.Error("Failed to store object in Redis: ", err)
// 		return err
// 	}
// 	return nil
// }

// // Get retrieves the value associated with the specified key from Redis.
// // Uses the Redis GET command and logs any errors encountered.
// // Returns the value as a string and an error if the operation fails.
// func (m *Module) Get(key string) (string, error) {
// 	ctx := context.Background()
// 	val, err := m.cli.Get(ctx, key).Result()
// 	if err != nil {
// 		m.logger.Error("Failed to get object from Redis: ", err)
// 		return "", err
// 	}
// 	return val, nil
// }

// // Delete removes the object associated with the specified key from Redis.
// // Uses the Redis DEL command and logs any errors encountered.
// // Does not return any value.
// func (m *Module) Delete(key string) {
// 	ctx := context.Background()
// 	err := m.cli.Del(ctx, key).Err()
// 	if err != nil {
// 		m.logger.Error("Failed to delete object from Redis: ", err)
// 	}
// }

// // New creates a new instance of the Redis module.
// // It initializes the logger and registers lifecycle hooks for startup and shutdown.
// // Returns the initialized Module instance.
// func New(lc fx.Lifecycle, log *zapModule.Module) *Module {
// 	m := &Module{
// 		logger: log.SugaredLogger(),
// 	}
// 	lc.Append(fx.Hook{
// 		OnStart: m.startup,
// 		OnStop:  m.stop,
// 	})
// 	return m
// }

func New(lc fx.Lifecycle, log zapModule.Module) *redis.Client {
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
