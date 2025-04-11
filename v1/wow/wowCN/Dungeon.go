package wowCN

import (
	"MythicStone/v1/utils/log"
	"net/http"
	"net/url"
	"time"
)

func RequestPlayerDungeonRating(token string) []byte {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("RequestPlayerDungeonRating cost ", cost)
	}()

	baseUrl, err := url.Parse("https://webapi.blizzard.cn/wow-armory-server/api/do")

	params := url.Values{}
	params.Add("api", "mythic_keystone_season")
	params.Add("token", token)
	baseUrl.RawQuery = params.Encode()

	log.Debugf("Reqeust character dungeon rating from %s", baseUrl.String())
	req, err := http.NewRequest("GET", baseUrl.String(), nil)
	if err != nil {
		return nil
	}

	buf := request(req)

	return buf
}
func RequestPlayerDungeonScoreThisWeek(token string) []byte {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("RequestPlayerDungeonScoreThisWeek cost ", cost)
	}()

	baseUrl, err := url.Parse("https://webapi.blizzard.cn/wow-armory-server/api/do")

	params := url.Values{}
	params.Add("api", "mythic_keystone_profile")
	params.Add("token", token)
	baseUrl.RawQuery = params.Encode()

	log.Debugf("Request player period dungeon summary from %s", baseUrl.String())
	req, err := http.NewRequest("GET", baseUrl.String(), nil)
	if err != nil {
		return nil
	}

	buf := request(req)

	return buf
}
