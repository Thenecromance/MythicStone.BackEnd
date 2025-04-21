package initialize

import (
	"MythicStone/v1/Converters"
	"MythicStone/v1/services/clientService"
	"MythicStone/v1/services/dungeonService"
	"MythicStone/v1/services/opScoreService"
	"MythicStone/v1/storage/locals/cache"
	"MythicStone/v1/utils/log"
	"time"
)

func ToolInitialize() error {
	start := time.Now()
	log.Initialize()
	//gorm init
	{
		log.Info("start to initialize gorm...")
		if err := gormInit(); err != nil {
			return err
		}
		migration()
		log.Infof("finish to initialize gorm cost:%s", time.Since(start))
	}
	return nil
}
func Initialize() error {
	start := time.Now()
	log.Initialize()
	Converters.Initialize()
	//gorm init
	{
		log.Info("start to initialize gorm...")
		if err := gormInit(); err != nil {
			return err
		}
		migration()
		log.Infof("finish to initialize gorm cost:%s", time.Since(start))
	}

	// redis init
	{
		start = time.Now()
		log.Infof("start to initialize redis...")
		if err := redisInit(); err != nil {
			return err
		}

		log.Infof("finish to initialize redis cost:%s", time.Since(start))
		{
			cache.RedisLoadPlayerSummary()
		}
	}
	if err := clientService.Initialize(); err != nil {
		return err
	}

	opScoreService.Initialize()
	dungeonService.UpdateSeasonID()
	return nil
}
