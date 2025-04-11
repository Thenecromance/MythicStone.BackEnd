package playerService

import (
	"MythicStone/v1/Converters/ServerConverter"
	"MythicStone/v1/model/wow/gameModel"
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals"
	"MythicStone/v1/storage/remote"
	"MythicStone/v1/utils"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowCN"
	"context"
	"encoding/json"
	"sync"
	"time"
)

func getExpireDuration(ctx context.Context, tag string) time.Duration {
	val := ctx.Value(tag)
	if val == nil {
		return time.Hour * 24
	}

	return time.Duration(val.(int)) * time.Hour
}

func UpdatePlayerInfo(ctx context.Context, name, slug string) *playerModel.PlayerInfo {

	log.Debug("Remote Get Player Info")
	info, token := remote.GetPlayerInfo(name, slug)
	if info == nil {
		log.Debug("Player not found")
		return nil
	}
	if info.RoleID == 0 || info.BNetID == 0 {
		log.Debug("Player's Battle Net BNetID not found")
		return nil
	}

	if info.AllowToShow == false {
		log.Debug("Player not allowed to show")
		return nil
	}

	locals.StorePlayerInfo(info)
	tokens := &playerModel.PlayerToken{
		RoleID: info.RoleID,
		Token:  token,
	}
	tokens.Updated = info.Updated

	locals.StorePlayerToken(tokens)

	return info
}

func GetPlayerInfo(ctx context.Context, name, server string) *playerModel.PlayerInfo {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("GetPlayerInfo cost ", cost)
	}()

	slug := ServerConverter.NameToSlug(server)
	if slug == "" {
		return nil
	}

	// player in db
	if info := locals.GetPlayerInfo(name, slug); info != nil {
		if !utils.IsTimeout(info.Updated, true, getExpireDuration(ctx, TagUserExpireTime)) {
			log.Debug("Local player info is valid")
			return info
		}
		log.Debug("Local player info has expired")
	}

	return UpdatePlayerInfo(ctx, name, slug)

}

func GetPlayerDetail(ctx context.Context, name, server string) (info *playerModel.PlayerBaseInfo,
	best *playerModel.BestScoreBase,
	thisWeek *playerModel.ThisWeekDungeonSummaryBase,
	roleScore *playerModel.RoleDungeonScoreSummaryBase,
) {

	var _sync sync.WaitGroup
	go func() {
		_sync.Add(1)

		if player := GetPlayerInfo(ctx, name, server); player != nil {
			info = &player.PlayerBaseInfo
		}
		_sync.Done()
	}()
	go func() {
		_sync.Add(1)
		if bestScore := GetPlayerBestDungeonScore(ctx, name, server); bestScore != nil {
			best = &bestScore.BestScoreBase
		}
		_sync.Done()
	}()
	go func() {
		_sync.Add(1)
		if summary := GetPlayerThisWeekDungeonScore(ctx, name, server); summary != nil {
			thisWeek = &summary.ThisWeekDungeonSummaryBase
		}
		_sync.Done()
	}()

	if summary := GetPlayerDungeonScore(ctx, name, server); summary != nil {
		roleScore = &summary.RoleDungeonScoreSummaryBase
	}

	_sync.Wait()
	return
}

func GetPlayerEquipment(token string) *gameModel.PlayerEquipment {
	buf := wowCN.RequestPlayerEquipment(token)
	resp := gameModel.EquipmentResponseCN{}

	if err := json.Unmarshal(buf, &resp); err != nil {
		log.Error(err)
	}

	equipment := resp.Data
	return &equipment
}

func GetPlayerSpecialization(token string) *gameModel.SpecializationsCN {
	buf := wowCN.GetSpecialization(token)
	resp := gameModel.ResponseCN{}

	if err := json.Unmarshal(buf, &resp); err != nil {
		log.Error(err)
	}
	return &resp.Data

}

func GetPlayerToken(ctx context.Context, name, server string) string {
	return getPlayerToken(ctx, name, server)
}

func GetPlayerRating(name, server string) {
	log.Info("Request Player Rating for ", name, server)
	slug := ServerConverter.NameToSlug(server)
	info := GetPlayerInfo(context.Background(), name, slug)
	if info == nil {
		return
	}

	_ = remoteUpdatePlayerDungeonInfo(context.Background(), name, server)
}
