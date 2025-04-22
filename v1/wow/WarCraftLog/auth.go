package WarCraftLog

import (
	"MythicStone/v1/global"
	"MythicStone/v1/utils/log"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	auth_url = "https://www.warcraftlogs.com/oauth/token"
)

type authenticator struct {
	token string
	wg    sync.WaitGroup
	lock  sync.Mutex
}

func (a *authenticator) authorization() {
	defer a.wg.Done()

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	body := bytes.NewBufferString(data.Encode())

	req, _ := http.NewRequest("POST", auth_url, body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	req.SetBasicAuth(global.Setting.WCLToken.ClientID, global.Setting.WCLToken.ClientSecret)
	cli := http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		log.Error(err.Error())
		return
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("fail to request data from WarCraftLog, err: ", err)
		return
	}
	a.parsetoken(buf)
}

func (a *authenticator) parsetoken(buf []byte) {
	var response struct {
		AccessToken string `json:"access_token"`
	}
	err := json.Unmarshal(buf, &response)
	if err != nil {
		log.Error("unable to unmarshal token response , with error ", err, "\nbuffer is ", string(buf))
		return
	}
	a.lock.Lock()
	defer a.lock.Unlock()
	a.token = response.AccessToken
	log.Debug("get WCL token: ", a.token)
}

func (a *authenticator) safeToken() string {
	a.wg.Wait()
	time.Sleep(100 * time.Millisecond)
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.token
}

func newAuthenticator() *authenticator {
	a := &authenticator{}
	a.wg.Add(1)
	go a.authorization()
	return a
}
