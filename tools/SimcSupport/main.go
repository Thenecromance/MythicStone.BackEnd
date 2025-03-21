package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
)

type FullRealm struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Names struct {
		EnUS string `json:"en_US"`
		EsMX string `json:"es_MX"`
		PtBR string `json:"pt_BR"`
		DeDE string `json:"de_DE"`
		EnGB string `json:"en_GB"`
		EsES string `json:"es_ES"`
		FrFR string `json:"fr_FR"`
		ItIT string `json:"it_IT"`
		RuRU string `json:"ru_RU"`
		KoKR string `json:"ko_KR"`
		ZhTW string `json:"zh_TW"`
		ZhCN string `json:"zh_CN"`
	} `json:"names"`
}

type CNRealm struct {
	Id         string `json:"id"`
	ServerId   int    `json:"serverId"`
	ServerName string `json:"serverName"`
	ServerSlug string `json:"serverSlug"`
}

func main() {

	cli := http.Client{}
	resp, _ := cli.Get("https://api.cc.163.com/v1/mixteamcoop/wow_formal/serverList")
	defer resp.Body.Close()
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var response struct {
		Data []*CNRealm `json:"data"`
	}

	json.Unmarshal(buf, &response)

	var result struct {
		Realms []FullRealm `json:"realms"`
	}
	result.Realms = make([]FullRealm, 0, len(response.Data))

	for _, realm := range response.Data {
		r := FullRealm{
			Name: realm.ServerName,
			Slug: realm.ServerSlug,
		}
		r.Names.EnUS = realm.ServerName
		r.Names.EsMX = realm.ServerName
		r.Names.PtBR = realm.ServerName
		r.Names.DeDE = realm.ServerName
		r.Names.EnGB = realm.ServerName
		r.Names.EsES = realm.ServerName
		r.Names.FrFR = realm.ServerName
		r.Names.ItIT = realm.ServerName
		r.Names.RuRU = realm.ServerName
		r.Names.KoKR = realm.ServerName
		r.Names.ZhTW = realm.ServerName
		r.Names.ZhCN = realm.ServerName
		result.Realms = append(result.Realms, r)
	}
	res, _ := json.Marshal(result)
	os.WriteFile("./cn.json", res, 0644)
	println(string(res))
}
