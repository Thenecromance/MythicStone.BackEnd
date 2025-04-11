package opScoreService

import (
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/model/wowopModel"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowop"
	"fmt"
)

var (
	mod      *wowop.WowOp
	cacheMap map[string]*playerModel.OpScore
)

func Initialize() {
	cacheMap = make(map[string]*playerModel.OpScore)
	mod = wowop.New()

}

func calculate(data *wowopModel.PlayerScoreSummary) *playerModel.OpScore {
	s := &playerModel.OpScore{
		SpecScore: make(map[int]float32),
		Brackets:  make(map[int]map[int]float32),
	}
	// summary score
	if data.Overall > 0 {
		s.Score = float32(data.Overall) / 10
	}

	for specId, specData := range data.SpecScores {
		s.TotalRuns += specData.RunTimes
		s.SpecScore[specId] = float32(specData.Score) / 10
		// brackets
		for bracket, score := range specData.Brackets {
			if _, ok := s.Brackets[bracket]; !ok {
				s.Brackets[bracket] = make(map[int]float32)
			}
			s.Brackets[bracket][specId] = float32(score) / 10
		}
	}

	return s
}

func UpdatePlayerOpScore() {
	mod.Update()
	log.Debug("UpdatePlayerOpScore")
	for _, v := range mod.GetCNDB() {
		tmp := v.(*wowopModel.PlayerScoreSummary)
		cacheMap[fmt.Sprintf("%s-%s", tmp.PlayerName, tmp.RealmName)] = calculate(tmp)
	}
	log.Debug("UpdatePlayerOpScore finish")
}

func GetPlayerOpScoreSummary(name, server string) float32 {
	if res := GetPlayerOpScoreDetail(name, server); res == nil {
		return 0
	} else {
		return res.Score
	}
}

func GetPlayerOpScoreDetail(name, server string) *playerModel.OpScore {
	return cacheMap[fmt.Sprintf("%s-%s", name, server)]
}

func GetAllCache() map[string]*playerModel.OpScore {
	return cacheMap
}
