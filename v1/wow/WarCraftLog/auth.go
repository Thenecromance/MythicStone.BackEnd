package WarCraftLog

import (
	"MythicStone/v1/global"
	"MythicStone/v1/utils/log"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
)

var (
	accessToken string
)

func _auth() []byte {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	body := bytes.NewBufferString(data.Encode())

	req, _ := http.NewRequest("POST", "https://www.warcraftlogs.com/oauth/token", body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	req.SetBasicAuth(global.Setting.WCLToken.ClientID, global.Setting.WCLToken.ClientSecret)
	cli := http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		log.Error(err.Error())
		return nil
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("fail to request data from WarCraftLog, err: ", err)
		return nil
	}
	return buf
}

// auth is used to get the access token from WarCraftLog
func auth() {
	buf := _auth()
	if buf == nil {
		log.Error("failed to get token from WarCraftLog server")
		return
	}
	var response struct {
		AccessToken string `json:"access_token"`
	}
	err := json.Unmarshal(buf, &response)
	if err != nil {
		log.Error("unable to unmarshal token response , with error ", err, "\nbuffer is ", string(buf))
		return
	}
	accessToken = response.AccessToken
}
