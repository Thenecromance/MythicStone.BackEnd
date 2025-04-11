package cache

import (
	"MythicStone/v1/global"
	"MythicStone/v1/storage/locals/db"
	"MythicStone/v1/utils/log"
	"context"
	"fmt"
	"strconv"
)

const (
	PlayerInfoKey = "pInfo"
)

func RedisLoadPlayerSummary() {
	if global.Redis == nil {
		log.Info("Redis is nil , player summary load failed")
		return
	}

	// load player summary from redis
	summary := db.GetPlayerAllSummary()
	if summary == nil {
		log.Info("player summary is nil")
		return
	}

	// store player summary to redis
	for _, v := range summary {
		if v.RoleID == 0 || v.BNetID == 0 {
			continue
		}

		key := fmt.Sprintf("%s:%s-%s", PlayerInfoKey, v.Name, v.Realm)
		global.Redis.HSet(context.Background(), key, v.BNetID, v.RoleID)
	}

}

func PlayerInDB(name, slug string) bool {
	if global.Redis == nil {
		log.Info("Redis is nil , player summary load failed")
		return false
	}

	key := fmt.Sprintf("%s:%s-%s", PlayerInfoKey, name, slug)
	if global.Redis.Exists(context.Background(), key).Val() == 1 {
		return true
	}

	return false
}

func GetPlayerRoleID(name, slug string) int {
	if global.Redis == nil {
		log.Info("Redis is nil , player summary load failed")
		return 0
	}

	key := fmt.Sprintf("%s:%s-%s", PlayerInfoKey, name, slug)
	roleID := global.Redis.HGet(context.Background(), key, "roleID").Val()
	if roleID == "" {
		return 0
	}

	result, err := strconv.Atoi(roleID)
	if err != nil {
		log.Error(err)
		return 0
	}
	return result
}

func GetPlayerBNetID(name, slug string) int {
	if global.Redis == nil {
		log.Info("Redis is nil , player summary load failed")
		return 0
	}

	key := fmt.Sprintf("%s:%s-%s", PlayerInfoKey, name, slug)
	bNetID := global.Redis.HGet(context.Background(), key, "bNetID").Val()
	if bNetID == "" {
		return 0
	}

	result, err := strconv.Atoi(bNetID)
	if err != nil {
		log.Error(err)
		return 0
	}
	return result
}

func StorePlayerInfo(name, slug string, roleID, bNetID int) {
	if global.Redis == nil {
		log.Info("Redis is nil , player summary load failed")
		return
	}

	key := fmt.Sprintf("%s:%s-%s", PlayerInfoKey, name, slug)
	global.Redis.HSet(context.Background(), key, bNetID, roleID)
}

func GetPlayerRoleIDAndBNetID(name, slug string) (int, int) {
	if global.Redis == nil {
		log.Info("Redis is nil , player summary load failed")
		return 0, 0
	}

	key := fmt.Sprintf("%s:%s-%s", PlayerInfoKey, name, slug)
	roleID, _ := global.Redis.HGet(context.Background(), key, "roleID").Int()
	bNetID, _ := global.Redis.HGet(context.Background(), key, "bNetID").Int()

	return roleID, bNetID
}
