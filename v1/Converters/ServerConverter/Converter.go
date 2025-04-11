package ServerConverter

import (
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowCN"
	"encoding/json"
	"time"
)

var (
	mapNameToSlug map[string]string
	mapSlugToName map[string]string
)

func parse(buf []byte) error {
	var object struct {
		Code int `json:"code"`
		Data []struct {
			ServerName string `json:"serverName"`
			ServerSlug string `json:"serverSlug"`
		}
	}

	err := json.Unmarshal(buf, &object)
	if err != nil {
		return err
	}

	for _, v := range object.Data {
		mapNameToSlug[v.ServerName] = v.ServerSlug
		mapSlugToName[v.ServerSlug] = v.ServerName
	}
	return nil
}
func Initialize() {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Infof("Server List data initialized, duration: %d ms", cost.Milliseconds())
	}()

	mapNameToSlug = make(map[string]string)
	mapSlugToName = make(map[string]string)

	buf := wowCN.UpdateServerList()
	if buf == nil {
		return
	}

	if err := parse(buf); err != nil {
		log.Error(err)
	}
}

func NameToSlug(name string) string {
	if v, ok := mapNameToSlug[name]; ok {
		return v
	} else if _, ok := mapSlugToName[name]; ok {
		return name
	} else {
		return ""
	}
}

func SlugToName(slug string) string {
	if v, ok := mapSlugToName[slug]; ok {
		return v
	} else if _, ok := mapNameToSlug[slug]; ok {
		return slug
	} else {
		return ""
	}
}
