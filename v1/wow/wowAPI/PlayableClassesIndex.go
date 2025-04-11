package wowAPI

import (
	"MythicStone/v1/model/wow/metaModel"
	"encoding/json"
)

func RequestPlayableClassesIndex() []metaModel.Class {
	/*	url := "https://us.api.blizzard.com/data/wow/playable-class/index?namespace=static-us&locale=zh_CN"
		req, _ := http.NewRequest("GET", url, nil)

		buf := requestWithToken(req)*/
	buf := apiStatic("/data/wow/playable-class/index")
	var response struct {
		Link    string            `json:"_links"`
		Classes []metaModel.Class `json:"classes"`
	}
	json.Unmarshal(buf, &response)

	return response.Classes
}
