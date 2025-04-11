package wowAPI

import (
	"MythicStone/v1/model/wow/dungeonModel"
	"MythicStone/v1/utils/log"
	"encoding/json"
	"fmt"
)

func RequestDungeonList() []dungeonModel.Dungeon {
	/*	url := "https://us.api.blizzard.com/data/wow/mythic-keystone/dungeon/index?namespace=dynamic-us&locale=zh_CN"
		req, _ := http.NewRequest("GET", url, nil)

		buf := requestWithToken(req)*/

	buf := api("/data/wow/mythic-keystone/dungeon/index")
	var response struct {
		Link     string                 `json:"_links"`
		Dungeons []dungeonModel.Dungeon `json:"dungeons"`
	}
	json.Unmarshal(buf, &response)

	return response.Dungeons
}

func RequestDungeonByID(id int) *dungeonModel.DungeonDetail {

	/*url := fmt.Sprintf("https://us.api.blizzard.com/data/wow/mythic-keystone/dungeon/%d?namespace=dynamic-us&locale=zh_CN", id)
	req, _ := http.NewRequest("GET", url, nil)
	buf := requestWithToken(req)*/

	buf := api(fmt.Sprintf("/data/wow/mythic-keystone/dungeon/%d", id))
	var response struct {
		Links struct {
			Self struct {
				Href string `json:"href"`
			} `json:"self"`
		} `json:"_links"`
		Id   int    `json:"id"`
		Name string `json:"name"`
		Map  struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"map"`
		Zone struct {
			Slug string `json:"slug"`
		} `json:"zone"`
		Dungeon struct {
			Key struct {
				Href string `json:"href"`
			} `json:"key"`
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"dungeon"`
		KeystoneUpgrades []struct {
			UpgradeLevel       int `json:"upgrade_level"`
			QualifyingDuration int `json:"qualifying_duration"`
		} `json:"keystone_upgrades"`
		IsTracked bool `json:"is_tracked"`
	}
	json.Unmarshal(buf, &response)

	detail := &dungeonModel.DungeonDetail{
		ID:               response.Id,
		Name:             response.Name,
		MapID:            response.Map.Id,
		DungeonID:        response.Dungeon.Id,
		KeyStoneUpgrade1: response.KeystoneUpgrades[0].QualifyingDuration,
		KeyStoneUpgrade2: response.KeystoneUpgrades[1].QualifyingDuration,
		KeyStoneUpgrade3: response.KeystoneUpgrades[2].QualifyingDuration,
		IsTracked:        response.IsTracked,
	}
	return detail
}

func RequestDungeonCurrentPeriod() int {
	/*url := "https://us.api.blizzard.com/data/wow/mythic-keystone/period/index?namespace=dynamic-us&locale=zh_CN"
	req, _ := http.NewRequest("GET", url, nil)
	buf := requestWithToken(req)*/
	buf := api("/data/wow/mythic-keystone/period/index")
	var response struct {
		CurrentPeriod struct {
			Id int `json:"id"`
		} `json:"current_period"`
	}
	json.Unmarshal(buf, &response)

	return response.CurrentPeriod.Id
}

func GetDungeonSeasonInfo() *dungeonModel.CurrentSeasonInfo {
	/*	url := "https://us.api.blizzard.com/data/wow/mythic-keystone/season/index?namespace=dynamic-us&locale=zh_CN"
		req, _ := http.NewRequest("GET", url, nil)
		buf := requestWithToken(req)*/
	buf := api("/data/wow/mythic-keystone/season/index")
	var response struct {
		CurrentSeason struct {
			Id int `json:"id"`
		} `json:"current_season"`
	}
	json.Unmarshal(buf, &response)

	/*url = fmt.Sprintf("https://us.api.blizzard.com/data/wow/mythic-keystone/season/%d?namespace=dynamic-us&locale=zh_CN", response.CurrentSeason.Id)
	req, _ = http.NewRequest("GET", url, nil)
	buf = requestWithToken(req)*/

	buf = api(fmt.Sprintf("/data/wow/mythic-keystone/season/%d", response.CurrentSeason.Id))
	log.Info(string(buf))
	var detail struct {
		SeasonID int `json:"id"`
		Periods  []struct {
			PeriodID int `json:"id"`
		} `json:"periods"`
		SeasonName string `json:"season_name"`
	}
	json.Unmarshal(buf, &detail)

	return &dungeonModel.CurrentSeasonInfo{
		SeasonID: detail.SeasonID,
		PeriodID: detail.Periods[len(detail.Periods)-1].PeriodID,
		Name:     detail.SeasonName,
	}
	//return
}

func GetDungeonSeasonName(seasonID int) string {
	/*url := fmt.Sprintf("https://us.api.blizzard.com/data/wow/mythic-keystone/season/%d?namespace=dynamic-us&locale=zh_CN", seasonID)
	req, _ := http.NewRequest("GET", url, nil)
	buf := requestWithToken(req)*/

	buf := api(fmt.Sprintf("/data/wow/mythic-keystone/season/%d", seasonID))

	var response struct {
		Season string `json:"season_name"`
	}
	json.Unmarshal(buf, &response)

	return response.Season
}

func GetDungeonImages(dungeonId int) string {
	/*baseUrl := fmt.Sprintf("https://us.api.blizzard.com/data/wow/media/journal-instance/%d?namespace=static-us&locale=en_US", dungeonId)
	req, _ := http.NewRequest("GET", baseUrl, nil)
	buf := requestWithToken(req)*/

	buf := apiStatic(fmt.Sprintf("/data/wow/media/journal-instance/%d", dungeonId))

	var response struct {
		Links struct {
			Self struct {
				Href string `json:"href"`
			} `json:"self"`
		} `json:"_links"`
		Assets []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"assets"`
	}
	json.Unmarshal(buf, &response)
	return response.Assets[0].Value
}
