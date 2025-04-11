package wowAPI

import (
	"MythicStone/v1/model/wow/metaModel"
	"encoding/json"
)

func RequestPlayableRacesIndex() []metaModel.Race {
	/*url := "https://us.api.blizzard.com/data/wow/playable-race/index?namespace=static-us&locale=zh_CN"
	req, _ := http.NewRequest("GET", url, nil)

	buf := requestWithToken(req)*/

	buf := apiStatic("/data/wow/playable-race/index")

	var response struct {
		Link  string           `json:"_links"`
		Races []metaModel.Race `json:"races"`
	}

	json.Unmarshal(buf, &response)

	return response.Races

}
