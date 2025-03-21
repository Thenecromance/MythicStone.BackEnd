package wowCN

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

func RequestPlayerBNet(playerName, realm string) (roleId int, bID int) {
	baseUrl, err := url.Parse("https://api.cc.163.com/v1/mixteamcoop/wow_formal/queryRoleReduceProfile")

	params := url.Values{}
	params.Add("roleName", playerName)
	params.Add("serverName", realm)
	baseUrl.RawQuery = params.Encode()

	//url := "https://api.cc.163.com/v1/mixteamcoop/wow_formal/queryRoleReduceProfile?roleName=" + playerName + "&serverName=" + realm
	req, _ := http.NewRequest("GET", baseUrl.String(), nil)
	req.Host = "api.cc.163.com"

	buf := request(req)

	var response struct {
		Data struct {
			BaseInfo struct {
				RoleId string `json:"roleId"`
				BNetId int    `json:"bnetId"`
			} `json:"baseInfo"`
		} `json:"data"`
	}

	err = json.Unmarshal(buf, &response)
	if err != nil {
		return
	}

	atoi, err := strconv.Atoi(response.Data.BaseInfo.RoleId)
	if err != nil {
		return
	}

	roleId = atoi
	bID = response.Data.BaseInfo.BNetId
	return
}
