package remote

import (
	"MythicStone/v1/model/wow/dungeonModel"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowAPI"
	"sync"
	"time"
)

func GetDungeonCurrentSeason() *dungeonModel.CurrentSeasonInfo {
	return wowAPI.GetDungeonSeasonInfo()
}

func GetDungeonList() []*dungeonModel.DungeonDetail {
	log.Info("start to update dungeons info from remote by API")
	start := time.Now()
	defer log.Info("dungeons info has been updated from remote , cost time:", time.Since(start))
	lists := wowAPI.RequestDungeonList()
	dungeons := make([]*dungeonModel.DungeonDetail, 0)
	var lock sync.Mutex
	var wg sync.WaitGroup

	for _, v := range lists {
		func(id int) {
			lock.Lock()
			wg.Add(1)
			defer wg.Done()
			dungeons = append(dungeons, wowAPI.RequestDungeonByID(id))
			dungeons[len(dungeons)-1].ShortCut = GetDungeonImagesResources(dungeons[len(dungeons)-1].DungeonID)
			lock.Unlock()

		}(v.ID)
	}
	wg.Wait()

	return dungeons
}

func GetDungeonByID(dungeonID int) *dungeonModel.DungeonDetail {
	return wowAPI.RequestDungeonByID(dungeonID)
}

func GetDungeonImagesResources(dungeonID int) string {

	imgUrl := wowAPI.GetDungeonImages(dungeonID)
	imgUrl = imgUrl[len("https://render.worldofwarcraft.com/us/zones/"):]

	/*img := &dungeonModel.DungeonImages{
		DungeonID: dungeonID,
		Image:     imgUrl,
	}*/
	return imgUrl
}
