package playerService

import (
	"MythicStone/v1/Converters/ServerConverter"
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals"
	"MythicStone/v1/utils"
	"MythicStone/v1/utils/log"
	"context"
	"time"
)

func GetPlayerDungeonScore(ctx context.Context, name, server string) *playerModel.RoleDungeonScoreSummary {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("GetPlayerDungeonScore cost ", cost)
	}()

	slug := ServerConverter.NameToSlug(server)
	if slug == "" {
		log.Debug("server slug is wrong ", server)
		return nil
	}

	if roleID := locals.GetPlayerRoleID(name, slug); roleID != 0 {
		log.Debug("found player in db , try to get rating")
		score := locals.GetPlayerDungeonScore(name, slug)

		if score != nil && !utils.IsTimeout(score.Updated, true, getExpireDuration(ctx, TagScoreExpireTime)) {
			log.Debug("Player rating is valid")
			return score
		}
		log.Debug("Player rating is timeout, try to update")
		return remoteUpdatePlayerDungeonInfo(ctx, name, server)
	} else { // role id is 0
		return remoteUpdatePlayerDungeonInfo(ctx, name, server)
	}

}

func GetPlayerBestDungeonScore(ctx context.Context, name, server string) (result *playerModel.BestScore) {

	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("GetPlayerDungeonScore cost ", cost)
	}()

	slug := ServerConverter.NameToSlug(server)
	if slug == "" {
		return nil
	}

	//roleID := db.GetPlayerRoleID(name, slug) // if there is no roleID, means sql don't have this player info

	if bid := locals.GetPlayerBNetID(name, slug); bid != 0 { //player not exists
		// try to find in database first
		score := locals.GetPlayerBestRating(bid)

		if score != nil && !utils.IsTimeout(score.Updated, true /* getExpireDuration(ctx, TagBestScoreExpireTime)*/, time.Duration(4*time.Hour)) { // don't need to update
			log.Debug("Player rating is valid")
			return score
		} else { // need to update
			roles := locals.GetPlayerListByBNetID(bid)
			//todo: update all roles in the list
			// iterate all roles in the listu

			for _, role := range roles {
				remoteUpdatePlayerDungeonInfo(ctx, role.Name, role.Realm)
			}

			return locals.GetPlayerBestRating(bid)
		}
	} else { // the first time to get this player
		// todo: clean up this function , looks so dirty now
		_, info := GetPlayerInfo(ctx, name, server)
		if info == nil {
			return nil
		}
		if info.AllowToShow == false {
			return nil
		}

		bid = info.BNetID

		summary := locals.GetPlayerBestRating(bid) // then try to find in database again

		if summary == nil {
			data := GetPlayerDungeonScore(ctx, name, server)
			result = &playerModel.BestScore{}
			result.BNetId = bid
			result.Rating = float64(data.Rating)
			result.Season = global.SeasonId
			return
		}

		return summary
	}

}

func GetPlayerThisWeekDungeonScore(ctx context.Context, name, server string) (result *playerModel.ThisWeekDungeonSummary) {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("GetPlayerThisWeekDungeonScore cost ", cost)
	}()

	thisWeekDataMerge := func(roleID int, dungeons []*playerModel.PeriodBestDungeon) *playerModel.ThisWeekDungeonSummary {
		summary := &playerModel.ThisWeekDungeonSummary{}
		summary.Dungeons = make([]playerModel.BestDungeon, 0)
		summary.RoleID = roleID
		for _, v := range dungeons {
			summary.Dungeons = append(summary.Dungeons, v.BestDungeon)
		}
		return summary
	}

	dataValid := func(data []*playerModel.PeriodBestDungeon) bool {
		return data != nil &&
			len(data) != 0 &&
			!utils.IsTimeout(data[0].Updated, true, getExpireDuration(ctx, TagBestScoreExpireTime))
	}

	slug := ServerConverter.NameToSlug(server)
	if slug == "" {
		return nil
	}

	roleID := locals.GetPlayerRoleID(name, slug) // if there is no roleID, means sql don't have this player info

	if roleID != 0 {
		score := locals.GetPlayerPeriodBestDungeon(roleID)

		if dataValid(score) {
			return thisWeekDataMerge(roleID, score)
		}
	}
	remoteUpdatePlayerDungeonInfo(ctx, name, server)
	score := locals.GetPlayerPeriodBestDungeon(roleID)
	return thisWeekDataMerge(roleID, score)
}
