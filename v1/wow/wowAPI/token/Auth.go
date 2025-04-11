package token

import (
	"MythicStone/v1/global"
	"MythicStone/v1/utils/log"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	accessToken string
	updateTimer *time.Timer
)

func updateNewToken() {
	log.Info("request new token authorization from blizzard API Server")
	var response struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	buf := request()
	if buf == nil {
		log.Error("failed to get token from blizzard server")
		return
	}
	//log.Debug(string(buf))
	err := json.Unmarshal(buf, &response)
	if err != nil {
		log.Error("unable to unmarshal token response , with error ", err, "\nbuffer is ", string(buf))
		return
	}

	accessToken = response.AccessToken

	if updateTimer == nil {
		updateTimer = time.NewTimer(time.Duration(response.ExpiresIn) * time.Second)
		go func(t *time.Timer) {
			for {
				<-t.C
				updateNewToken()
			}
		}(updateTimer)
	} else {
		updateTimer.Reset(time.Duration(response.ExpiresIn) * time.Second)
	}

}

func request() []byte {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	body := bytes.NewBufferString(data.Encode())

	req, _ := http.NewRequest("POST", "https://oauth.battle.net/token", body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	req.SetBasicAuth(global.Setting.Token.ClientID, global.Setting.Token.Token)

	cli := http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	return buf
}

func GetToken() string {
	if accessToken == "" {
		updateNewToken()
	}
	return accessToken
}
