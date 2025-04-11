package wowAPI

import (
	"MythicStone/v1/model/wow/metaModel"
	"encoding/json"
)

func RequestPlayableSpecializationsIndex() []metaModel.Specialization {

	/*	url := "https://us.api.blizzard.com/data/wow/playable-specialization/index?namespace=static-us&locale=zh_CN"
		req, _ := http.NewRequest("GET", url, nil)

		buf := requestWithToken(req)
	*/
	buf := apiStatic("/data/wow/playable-specialization/index")
	var response struct {
		Link            string                     `json:"_links"`
		Specializations []metaModel.Specialization `json:"character_specializations"`
	}
	json.Unmarshal(buf, &response)

	return response.Specializations
}
