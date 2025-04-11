package wowCN

import (
	"MythicStone/v1/utils/log"
	"net/http"
	"net/url"
)

func GetSpecialization(token string) []byte {
	baseUrl, err := url.Parse("https://webapi.blizzard.cn/wow-armory-server/api/do")

	params := url.Values{}
	params.Add("api", "specializations")
	params.Add("token", token)
	baseUrl.RawQuery = params.Encode()

	log.Debugf("RequestPlayerDungeonRating %s", baseUrl.String())
	req, err := http.NewRequest("GET", baseUrl.String(), nil)
	if err != nil {
		return nil
	}

	buf := request(req)

	return buf
}
