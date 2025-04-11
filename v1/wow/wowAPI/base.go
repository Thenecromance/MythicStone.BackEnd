package wowAPI

import (
	"MythicStone/v1/utils/log"
	"net/http"
	"time"
)

const (
	region    = "us"
	apiServer = "https://" + region + ".api.blizzard.com"
	local     = "zh_CN"
	namespace = "dynamic-" + region
	static    = "static-" + region
	profile   = "profile-" + region
)

func api(path string) []byte {
	finalURL := apiServer + path + "?namespace=" + namespace + "&locale=" + local
	return request(finalURL)
}

func apiStatic(path string) []byte {
	finalURL := apiServer + path + "?namespace=" + static + "&locale=" + local
	return request(finalURL)
}

func apiProfile(path string) []byte {
	finalURL := apiServer + path + "?namespace=" + profile + "&locale=" + local
	return request(finalURL)
}

func request(url string) []byte {
	start := time.Now()
	req, _ := http.NewRequest("GET", url, nil)
	buf := requestWithToken(req)

	defer log.Debugf("request url: %s\nresponse: %s\n cost: %s", url, string(buf)[0:10], time.Since(start))
	return buf
}
