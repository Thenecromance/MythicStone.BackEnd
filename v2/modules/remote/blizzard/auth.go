package blizzardModule

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	"github.com/spf13/viper"
)

func init() {

	viper.SetDefault(tag+".auth_url", "https://us.battle.net/oauth/token")
	viper.SetDefault(tag+".client_id", "")
	viper.SetDefault(tag+".client_secret", "")
}
func (m *Module) parseToken(buf []byte) {
	var response struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}

	err := json.Unmarshal(buf, &response)
	if err != nil {
		return
	}

	m.token = response.AccessToken
}

func (m *Module) authorization() {

	m.authLock.Lock()
	defer m.authLock.Unlock()

	m._logger.Debug("start to authorization blizzard api...")
	m.auth_url = viper.GetString(tag + ".auth_url")
	m.region = viper.GetString(tag + ".region")
	m.client_id = viper.GetString(tag + ".client_id")
	m.client_secret = viper.GetString(tag + ".client_secret")

	if m.auth_url == "" || m.client_id == "" || m.client_secret == "" {
		m._logger.Error("blizzard api config is empty")
		return
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials") // just temp to use client authorization
	body := bytes.NewBufferString(data.Encode())

	req, _ := http.NewRequest("POST", m.auth_url, body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	req.SetBasicAuth(m.client_id, m.client_secret)
	cli := &http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	m.parseToken(buf)

}
