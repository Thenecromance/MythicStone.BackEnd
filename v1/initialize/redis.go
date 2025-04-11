package initialize

import (
	"MythicStone/v1/global"
	"context"
	"github.com/redis/go-redis/v9"
)

func redisInit() (err error) {
	global.Redis = redis.NewClient(&redis.Options{
		Addr:       global.Setting.Redis.Addr,
		Password:   global.Setting.Redis.PassWord,
		DB:         global.Setting.Redis.DB,
		MaxRetries: global.Setting.Redis.MaxRetries,
	})

	ctx := context.Background()
	if _, err = global.Redis.Ping(ctx).Result(); err != nil {
		return err
	}
	return nil
}
