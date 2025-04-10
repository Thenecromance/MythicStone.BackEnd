package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	"github.com/spf13/viper"
)

const tag = "api.blizzard."

func Authorization() (token string, expire_time int64) {

	auth_url := viper.GetString(tag + "auth_url")
	client_id := viper.GetString(tag + "client_id")
	client_secret := viper.GetString(tag + "client_secret")

	if client_id == "" || client_secret == "" {
		panic("client_id or client_secret is empty")
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials") // just temp to use client authorization
	body := bytes.NewBufferString(data.Encode())

	req, _ := http.NewRequest("POST", auth_url, body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	req.SetBasicAuth(client_id, client_secret)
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
	return parseToken(buf)
}

func parseToken(buf []byte) (token string, expire_time int64) {
	var response struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}

	err := json.Unmarshal(buf, &response)
	if err != nil {
		return
	}

	token = response.AccessToken
	expire_time = int64(response.ExpiresIn)
	return
}

func Validation(token string) {
	panic("not implemented")
}
