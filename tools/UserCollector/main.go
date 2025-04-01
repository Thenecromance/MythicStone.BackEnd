package UserCollector

import (
	"MythicStone/initialize"
	"MythicStone/services/opScoreService"
	"MythicStone/services/playerService"
	"MythicStone/utils/Config"
	"MythicStone/utils/log"
	"strings"
)

func main() {
	if err := Config.Initialize(); err != nil {
		panic(err)
		return
	}
	if err := initialize.Initialize(); err != nil {
		panic(err)
		return
	}
	
	opScoreService.UpdatePlayerOpScore()

	cache := opScoreService.GetAllCache()
	log.Info("cache len:", len(cache))
	for k, _ := range cache {
		splits := strings.Split(k, "-")

		func(name, server string) {
			playerService.GetPlayerRating(name, server)
		}(splits[0], splits[1])
	}
	select {}
}
