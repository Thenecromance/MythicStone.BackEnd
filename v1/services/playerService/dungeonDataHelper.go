package playerService

import (
	"MythicStone/v1/Converters/ServerConverter"
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals"
	"MythicStone/v1/storage/remote"
	"context"
	"sync"
	"time"
)

func remoteUpdatePlayerDungeonInfo(ctx context.Context, name, server string) *playerModel.RoleDungeonScoreSummary {
	slug := ServerConverter.NameToSlug(server)
	if slug == "" {
		return nil
	}
	_, info := GetPlayerInfo(ctx, name, server)
	if info == nil {
		return nil
	}
	if !info.AllowToShow {
		return nil
	}
	//token := db.GetPlayerToken(info.RoleID) // get token then request remote server
	token := getPlayerToken(ctx, name, server)

	var wg sync.WaitGroup
	res := &playerModel.RoleDungeonScoreSummary{}
	// go func() {
	// 	wg.Add(1)
	// 	_remoteUpdatePlayerDungeonScoreThisWeek(ctx, info.RoleID, token)
	// 	wg.Done()
	// }()

	res = _remoteUpdatePlayerDungeonScore(ctx, info.RoleID, info.BNetID, token)
	wg.Wait()
	return res
}

func _remoteUpdatePlayerDungeonScore(ctx context.Context, roleID, bNetID int, token string) *playerModel.RoleDungeonScoreSummary {
	score, dungeonDetail := remote.GetPlayerDungeonRating(token)
	// this player doesn't have any score
	if dungeonDetail == nil {
		return nil
	}

	summary := &playerModel.RoleDungeonScoreSummary{}
	summary.Updated = time.Now().Unix()
	summary.Rating = score
	summary.RoleID = roleID

	for _, v := range dungeonDetail {
		summary.DungeonScores = append(summary.DungeonScores, &v.DungeonScoreBase)
	}

	go locals.StorePlayerDungeonScore(summary)

	// update best score
	best := &playerModel.BestScore{}
	best.BNetId = bNetID
	best.Rating = float64(score)
	if dungeonDetail != nil && len(dungeonDetail) > 0 {
		best.Season = dungeonDetail[0].Season
	}
	go locals.StorePlayerBestScore(best)

	return summary
}

func _remoteUpdatePlayerDungeonScorePeriod(ctx context.Context, roleId int, token string) {
	list := remote.GetPlayerDungeonScoreThisWeek(token)
	if list == nil {
		return
	}

	ratings := make([]*playerModel.PeriodBestDungeon, 0, len(list))
	for _, v := range list {
		score := &playerModel.PeriodBestDungeon{}
		{
			/*
				DungeonId         int     `json:"dungeon_id"  gorm:"index"`
				Season            int     `json:"season"`
				CompleteTimeStamp int64   `json:"completed_timestamp"`
				Duration          int     `json:"duration"` // seconds
				IsCompleted       bool    `json:"is_completed"`
				KeystoneLevel     int     `json:"keystone_level"`
				Rating            float32 `json:"rating"`

			*/
			score.RoleID = roleId
			score.Season = global.SeasonId
			score.Rating = v.Rating
			score.CompleteTimeStamp = v.CompleteTimeStamp
			score.Duration = v.Duration
			score.DungeonId = v.DungeonId
			score.IsCompleted = v.IsCompleted
			score.KeystoneLevel = v.KeystoneLevel
			score.Period = global.PeriodID
		}
		ratings = append(ratings, score)

	}
	locals.StorePlayerPeriodBestDungeon(ratings)

}
