package params

import "encoding/json"

type ServerListArgs struct {
	Page int `json:"page"`
}

func (s *ServerListArgs) ToJson() string {
	json, _ := json.Marshal(s)
	return string(json)
}

type PlayerData struct {
	ServerIdx  int `json:"serverIdx"`
	ServerPage int `json:"serverPage"`
}

func (s *PlayerData) ToJson() string {
	json, _ := json.Marshal(s)
	return string(json)
}
