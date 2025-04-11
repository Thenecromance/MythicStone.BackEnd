package wowCN

import (
	"MythicStone/v1/utils/log"
	"net/http"
	"net/url"
)

func SearchPlayer(playerName, realmSlug string) []byte {
	baseUrl, _ := url.Parse("https://webapi.blizzard.cn/wow-armory-server/api/index")
	{
		params := url.Values{}
		params.Add("realm_slug", realmSlug)
		params.Add("role_name", playerName)
		baseUrl.RawQuery = params.Encode()
	}
	log.Debugf("start to request player data from remote server %s", baseUrl.String())
	req, err := http.NewRequest("GET", baseUrl.String(), nil)
	if err != nil {
		log.Error("failed to create request", err)
		return nil
	}

	buf := request(req)

	return buf

}
