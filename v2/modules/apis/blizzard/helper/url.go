package helper

import (
	"fmt"
	"net/http"

	"github.com/spf13/viper"
)

const uri_format = "https://%s.battle.net/data/wow/%s/%s?namespace=%s-%s&locale=%s"

var _token string

func SetUpAuthedToken(token string) error {
	if token == "" {
		return fmt.Errorf("authorization token is empty")
	}

	_token = token
	return nil
}

func createUri(path string, sub string, namespace string) string {
	r := viper.GetString("api.blizzard.region")
	l := viper.GetString("api.blizzard.locale")
	return fmt.Sprintf(uri_format, r, path, sub, namespace, r, l)
}

func NewReqeust(method, path, sub, namespace string) *http.Request {
	uri := createUri(path, sub, namespace)

	req, err := http.NewRequest("GET", uri, nil)
	if err != nil {
		fmt.Println("create request error", err)
		return nil
	}

	req.Header.Set("Authorization", "Bearer "+_token)
	return req
}
