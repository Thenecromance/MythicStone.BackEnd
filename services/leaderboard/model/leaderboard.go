package model

import "MythicStone/services/player/model"

type LeaderBoard struct {
	TotalPlayer  int64                 `json:"total_player"`       // 总玩家数
	AverageScore float64               `json:"avg_keystone_level"` // 平均分
	TopPlayers   []*model.CharacterDTO `json:"players"`            // 前10名玩家
	Percentiles  []PercentileRating    `json:"percentiles"`        // 百分位排名
}

type PercentileRating struct {
	Percentile    string  `json:"percentile"`
	Rating        float64 `json:"rating"`
	KeystoneLevel int     `json:"keystoneLevel"`
	PlayerCount   int     `json:"playerCount"`
	Color         string  `json:"color"`
	Icon          string  `json:"icon"` // Assuming icon is a string URL or identifier
}
