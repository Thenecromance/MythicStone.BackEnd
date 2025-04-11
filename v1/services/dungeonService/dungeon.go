package dungeonService

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/dungeonModel"
	"MythicStone/v1/storage/locals"
	"MythicStone/v1/storage/remote"
	"MythicStone/v1/utils/log"
	"gorm.io/gorm/clause"
)

func GetSeasonDungeonList() []*dungeonModel.DungeonDetail {
	list := locals.GetDungeonList()

	if list == nil {
		log.Debug("dungeon list is empty, get from remote")
		UpdateDungeonService()
		locals.StoreDungeonDetails(list)
	}

	var dungeons []*dungeonModel.DungeonDetail
	for _, v := range list {
		if v.IsTracked {
			v.ShortCut = "https://render.worldofwarcraft.com/us/zones/" + v.ShortCut
			dungeons = append(dungeons, v)
		}
	}
	return dungeons
}

func UpdateSeasonID() {
	seasonInfo := remote.GetDungeonCurrentSeason()
	if seasonInfo == nil {
		log.Error("get season info failed")
		return
	}
	global.SeasonId = seasonInfo.SeasonID
	global.PeriodID = seasonInfo.PeriodID
	global.SeasonName = seasonInfo.Name

	log.Info("global.SeasonId:", global.SeasonId)
	log.Info("Current PeriodID: ", global.PeriodID)
	return
}

func UpdateDungeonService() {
	//TODO:Wrong Layer
	log.Debug("update dungeon details")
	list := remote.GetDungeonList()
	global.DB.Clauses(clause.OnConflict{UpdateAll: true}).Create(list)
}
