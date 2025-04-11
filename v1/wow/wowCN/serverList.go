package wowCN

import (
	"MythicStone/v1/utils/log"
	"encoding/json"
	"io"
	"net/http"
)

func UpdateServerList() []byte {
	buf := requestFromRemote()
	if buf == nil {
		log.Error("failed to get server list from remote")
		return nil
	}
	return buf
	/*data := parseServerList(buf)
	if data == nil {
		log.Error("failed to parse server list")
		return nil
	}
	return data*/
}

func requestFromRemote() []byte {
	url := "https://api.cc.163.com/v1/mixteamcoop/wow_formal/serverList"
	resp, err := http.Get(url)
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

func parseServerList(buf []byte) []struct {
	ServerName string `json:"serverName"`
	ServerSlug string `json:"serverSlug"`
} {

	var object struct {
		Code int `json:"code"`
		Data []struct {
			ServerName string `json:"serverName"`
			ServerSlug string `json:"serverSlug"`
		}
	}
	err := json.Unmarshal(buf, &object)
	if err != nil {
		return nil
	}
	return object.Data
}
