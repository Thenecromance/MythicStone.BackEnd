package RacesConverter

import (
	"MythicStone/v1/model/wow/metaModel"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowAPI"
	"time"
)

var (
	races []metaModel.Race
)

func Initialize() {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Infof("Race data initialized, duration: %d ms", cost.Milliseconds())
	}()

	data := wowAPI.RequestPlayableRacesIndex()
	races = make([]metaModel.Race, len(data))

	for i, v := range data {
		races[i] = v
	}
}

func GetRaceByID(id int) metaModel.Race {

	for _, v := range races {
		if v.ID == id {
			return v
		}
	}
	return metaModel.Race{}
}

func ByName(name string) int {

	for _, v := range races {
		if v.Name == name {
			return v.ID
		}
	}
	return 0
}
