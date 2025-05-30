package blizzardModule

import (
	"bytes"
	"io"
	"net/http"
	"net/url"

	"github.com/bytedance/sonic"
	"github.com/spf13/viper"
)

func init() {

}
func (m *Module) parseToken(buf []byte) {
	var response struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	m.logger.Debugf("blizzard api authorization response: %s", string(buf))
	err := sonic.Unmarshal(buf, &response)
	if err != nil {
		return
	}

	m.token = response.AccessToken
}

func (m *Module) authorization() {

	m.authLock.Lock()
	defer m.authLock.Unlock()

	m.logger.Debug("start to authorization blizzard api...")
	m.auth_url = viper.GetString(tag + ".auth_url")
	m.region = viper.GetString(tag + ".region")
	m.client_id = viper.GetString(tag + ".client_id")
	m.client_secret = viper.GetString(tag + ".client_secret")

	if m.auth_url == "" || m.client_id == "" || m.client_secret == "" {
		m.logger.Error("blizzard api config is empty")
		return
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials") // just temp to use client authorization

	body := bytes.NewBufferString(data.Encode())
	req, _ := http.NewRequest("POST", m.auth_url, body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	m.logger.Debugf("blizzard api authorization request: %s", req.URL.String())
	req.SetBasicAuth(m.client_id, m.client_secret)
	cli := &http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		m.logger.Errorf("blizzard api authorization error: %v", err)
		return
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	m.logger.Debugf("blizzard api authorization response: %s", string(buf))
	m.parseToken(buf)

}
