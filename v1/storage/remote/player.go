package remote

import (
	"MythicStone/v1/Converters/DungeonNameConverter"
	"MythicStone/v1/Converters/RacesConverter"
	"MythicStone/v1/Converters/ServerConverter"
	"MythicStone/v1/Converters/SpecializationConverter"
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowCN"
	"encoding/json"
	"time"
)

/*
Player info from remote server
*/

func GetPlayerInfo(name, slug string) (code int, data *playerModel.PlayerInfo, token string) {
	buf := wowCN.SearchPlayer(name, slug)
	var response struct {
		Code int `json:"code"`
		Data struct {
			CharacterSummary struct {
				Name   string `json:"name"`
				Gender struct {
					Type string `json:"type"`
				} `json:"gender"`
				Faction struct {
					Type string `json:"type"`
				} `json:"faction"`
				Race struct {
					Name string `json:"name"`
				} `json:"race"`
				Class struct {
					Id int `json:"id"`
				} `json:"character_class"`
				ActiveSpec struct {
					Name string `json:"name"`
				} `json:"active_spec"`
				Realm struct {
					Name string `json:"name"`
					Slug string `json:"slug"`
				} `json:"realm"`
				Level              int `json:"level"`
				LastLoginTimestamp int `json:"last_login_timestamp"`
				EquippedItemLevel  int `json:"equipped_item_level"`
			} `json:"character_summary"`
			Token string `json:"token"`
			Allow bool   `json:"allow"`
		} `json:"data"`
	}

	code = response.Code

	if response.Code != 0 {
		log.Info("error response code: ", response.Code)
		log.Info("error response: ", string(buf))
		return
	}
	if err := json.Unmarshal(buf, &response); err != nil {
		log.Info("error unmarshalling player info response: ", string(buf))
		log.Error(err)
		return
	}
	// store or update user data to the storage
	info := &playerModel.PlayerInfo{
		PlayerBaseInfo: playerModel.PlayerBaseInfo{
			Name:          response.Data.CharacterSummary.Name,
			Realm:         response.Data.CharacterSummary.Realm.Slug,
			Gender:        response.Data.CharacterSummary.Gender.Type == "MALE",
			Faction:       response.Data.CharacterSummary.Faction.Type == "ALLIANCE",
			Race:          RacesConverter.ByName(response.Data.CharacterSummary.Race.Name),
			Class:         response.Data.CharacterSummary.Class.Id,
			Spec:          SpecializationConverter.ByName(response.Data.CharacterSummary.ActiveSpec.Name).SpecializationId,
			Level:         response.Data.CharacterSummary.Level,
			LastLoginTime: int64(response.Data.CharacterSummary.LastLoginTimestamp),
			ItemLevel:     response.Data.CharacterSummary.EquippedItemLevel,
			AllowToShow:   response.Data.Allow,
		},
	}

	// record the player's role id and bnet id
	roleId, bNetId := wowCN.RequestPlayerBNet(name, ServerConverter.SlugToName(info.Realm))
	info.RoleID = roleId
	info.BNetID = bNetId

	info.Updated = time.Now().UnixMilli() // record the time when the data is stored
	return response.Code, info, response.Data.Token
}

func GetPlayerBNetID(name, slug string) int {
	_, bNetId := wowCN.RequestPlayerBNet(name, slug)
	return bNetId
}

func GetPlayerRoleID(name, slug string) int {
	roleId, _ := wowCN.RequestPlayerBNet(name, slug)
	return roleId
}

/*
M+ score from remote server
*/

func GetPlayerDungeonRating(token string) (float32, []*playerModel.DungeonScore) {
	buf := wowCN.RequestPlayerDungeonRating(token)

	var response struct {
		Data struct {
			BestRuns []struct {
				CompletedTimestamp int64 `json:"completed_timestamp"`
				Dungeon            struct {
					Id   int    `json:"id"`
					Name string `json:"name"`
				} `json:"dungeon"`
				Duration              int  `json:"duration"`
				IsCompletedWithinTime bool `json:"is_completed_within_time"`
				KeystoneLevel         int  `json:"keystone_level"`
				MythicRating          struct {
					Color struct {
						A int `json:"a"`
						B int `json:"b"`
						G int `json:"g"`
						R int `json:"r"`
					} `json:"color"`
					Rating float32 `json:"rating"`
				} `json:"mythic_rating"`
			} `json:"best_runs"`
			MythicRating struct {
				Rating float32 `json:"rating"`
			} `json:"mythic_rating"`
			Season struct {
				Key struct {
					Href string `json:"href"`
				} `json:"Key"`
				Id        int    `json:"id"`
				SeasonStr string `json:"season_str"`
			} `json:"season"`
		} `json:"data"`
	}

	if err := json.Unmarshal(buf, &response); err != nil {
		log.Error(err)
		return 0, nil
	}

	scores := make([]*playerModel.DungeonScore, 0, len(response.Data.BestRuns))
	for _, run := range response.Data.BestRuns {
		score := &playerModel.DungeonScore{}
		{
			score.DungeonId = DungeonNameConverter.GetDungeonByName(run.Dungeon.Name) // translate dungeon name to id
			score.Season = global.SeasonId
			score.CompleteTimeStamp = run.CompletedTimestamp
			score.Duration = run.Duration
			score.IsCompleted = run.IsCompletedWithinTime
			score.KeystoneLevel = run.KeystoneLevel
			score.Rating = run.MythicRating.Rating
		}
		scores = append(scores, score)
	}

	return response.Data.MythicRating.Rating, scores
}

func GetPlayerDungeonScoreThisWeek(token string) []*playerModel.DungeonScore {
	buf := wowCN.RequestPlayerDungeonScoreThisWeek(token)

	var response struct {
		Data struct {
			CurrentMythicRating struct {
				Rating float32 `json:"rating"`
			} `json:"current_mythic_rating"`
			CurrentPeriod struct {
				BestRuns []struct {
					CompletedTimestamp int64 `json:"completed_timestamp"`
					Dungeon            struct {
						Name string `json:"name"`
					} `json:"dungeon"`
					Duration              int  `json:"duration"`
					IsCompletedWithinTime bool `json:"is_completed_within_time"`
					KeystoneLevel         int  `json:"keystone_level"`
					MapRating             struct {
						Rating float32 `json:"rating"`
					} `json:"map_rating"`
					MythicRating struct {
						Rating float32 `json:"rating"`
					} `json:"mythic_rating"`
				} `json:"best_runs"`
			} `json:"current_period"`
		} `json:"data"`
	}

	if err := json.Unmarshal(buf, &response); err != nil {
		log.Error(err)
		return nil
	}

	scores := make([]*playerModel.DungeonScore, 0, len(response.Data.CurrentPeriod.BestRuns))
	for _, run := range response.Data.CurrentPeriod.BestRuns {
		score := &playerModel.DungeonScore{}
		score.DungeonId = DungeonNameConverter.GetDungeonByName(run.Dungeon.Name) // translate dungeon name to id
		score.Season = global.SeasonId
		score.CompleteTimeStamp = run.CompletedTimestamp
		score.Duration = run.Duration
		score.IsCompleted = run.IsCompletedWithinTime
		score.KeystoneLevel = run.KeystoneLevel
		score.Rating = run.MythicRating.Rating
		scores = append(scores, score)
	}

	return scores
}
