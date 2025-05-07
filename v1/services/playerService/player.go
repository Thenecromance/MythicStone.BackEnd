package playerService

import (
	"MythicStone/v1/Converters/ServerConverter"
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/gameModel"
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals"
	"MythicStone/v1/storage/remote"
	"MythicStone/v1/utils"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/WarCraftLog"
	"MythicStone/v1/wow/wowCN"
	"context"
	"encoding/json"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

func getExpireDuration(ctx context.Context, tag string) time.Duration {
	val := ctx.Value(tag)
	if val == nil {
		return time.Hour * 24
	}

	return time.Duration(val.(int)) * time.Hour
}

func UpdatePlayerInfo(ctx context.Context, name, slug string) (code int, info *playerModel.PlayerInfo) {

	log.Debug("Remote Get Player Info")
	code, info, token := remote.GetPlayerInfo(name, slug)
	if info == nil {
		log.Debug("Player not found")
		return
	}
	if info.RoleID == 0 || info.BNetID == 0 {
		log.Debug("Player's Battle Net BNetID not found")
		return
	}

	if !info.AllowToShow {
		log.Debug("Player not allowed to show")
		return
	}

	locals.StorePlayerInfo(info)

	tokens := &playerModel.PlayerToken{
		RoleID: info.RoleID,
		Token:  token,
	}
	tokens.Updated = info.Updated

	locals.StorePlayerToken(tokens)

	return
}

func GetPlayerInfo(ctx context.Context, name, server string) (code int, info *playerModel.PlayerInfo) {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("GetPlayerInfo cost ", cost)
	}()

	slug := ServerConverter.NameToSlug(server)
	if slug == "" {
		return 0, nil
	}

	// player in db
	if info := locals.GetPlayerInfo(name, slug); info != nil {
		if !utils.IsTimeout(info.Updated, true, getExpireDuration(ctx, TagUserExpireTime)) {
			log.Debug("Local player info is valid")
			return 0, info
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
	_sync.Add(3)
	go func() {
		defer _sync.Done()
		if _, player := GetPlayerInfo(ctx, name, server); player != nil {
			info = &player.PlayerBaseInfo
		}
	}()
	go func() {
		defer _sync.Done()
		if bestScore := GetPlayerBestDungeonScore(ctx, name, server); bestScore != nil {
			best = &bestScore.BestScoreBase
		}
	}()
	go func() {
		defer _sync.Done()

		if summary := GetPlayerThisWeekDungeonScore(ctx, name, server); summary != nil {
			thisWeek = &summary.ThisWeekDungeonSummaryBase
		}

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
	_, info := GetPlayerInfo(context.Background(), name, slug)
	if info == nil {
		return
	}

	_ = remoteUpdatePlayerDungeonInfo(context.Background(), name, server)
}

type PlayerData struct {
	Name          string  `json:"name"`
	Realm         string  `json:"realm"`
	Gender        bool    `json:"gender"`          // if true means this character is male
	Faction       bool    `json:"faction"`         // if true means this character is alliance
	Race          int     `json:"race"`            // race id
	Class         int     `json:"class"`           // class id
	Spec          int     `json:"spec"`            // spec id
	Level         int     `json:"level"`           // character level
	ItemLevel     int     `json:"item_level"`      // Equipment level
	BestRating    float32 `json:"best_rating"`     // if true means this character is allowed to login
	LastLoginTime int64   `json:"last_login_time"` // player last login time
	Rating        float32 `json:"rating"`          // Dungeon Score
	AllowToShow   bool    `json:"allow_to_show"`   // if true means this character is allowed to login
}

func RequestPlayersInfo(name string, realm string) *PlayerData {
	ctx := DefaultCtx()
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Info("[RequestPlayersInfo] ", name, "-", realm, " cost ", cost)
	}()

	slug := ServerConverter.NameToSlug(realm)

	if slug == "" {
		return nil
	}

	info := &playerModel.PlayerInfo{}
	rating := &playerModel.RoleDungeonScoreSummary{}

	// player in db
	if info = locals.GetPlayerInfo(name, slug); info != nil && !utils.IsTimeout(info.Updated, true, getExpireDuration(ctx, TagUserExpireTime)) {
		log.Debug("Local player info is valid")
	} else {
		var code int
		code, info = UpdatePlayerInfo(ctx, name, slug)
		if code != 0 {
			for retry := 0; retry < 3; retry++ {
				code, info = UpdatePlayerInfo(ctx, name, slug)
				if code == 0 {
					break
				}
			}
		}
	}

	if roleID := locals.GetPlayerRoleID(name, slug); roleID != 0 {
		log.Debug("found player in db , try to get rating")
		if rating = locals.GetPlayerDungeonScore(name, slug); rating != nil /*  && !utils.IsTimeout(rating.Updated, true, getExpireDuration(ctx, TagScoreExpireTime))  */ {
			log.Debug("Player rating is valid")
		} else {
			log.Debug("Player rating is timeout, try to update")
			rating = remoteUpdatePlayerDungeonInfo(ctx, name, realm)
		}
	} else { // role id is 0
		rating = remoteUpdatePlayerDungeonInfo(ctx, name, realm)
	}

	response := &PlayerData{}

	response.Name = info.Name
	response.Realm = ServerConverter.SlugToName(info.Realm)
	response.Gender = info.Gender
	response.Faction = info.Faction
	response.Race = info.Race
	response.Class = info.Class
	response.Spec = info.Spec
	response.Level = info.Level
	response.ItemLevel = info.ItemLevel
	response.LastLoginTime = info.LastLoginTime
	if rating == nil {
		response.Rating = 0
	} else {
		response.Rating = rating.Rating
	}

	return response

}

var wg sync.WaitGroup

func ReqeustAllPlayer() {
	// get all players from db
	players := make([]WarCraftLog.WCLPlayer, 0)
	global.DB.Find(&players)

	log.Infof("Total %d players", len(players))

	// rate limit
	rate := rate.NewLimiter(rate.Every(time.Second), 100)

	for _, player := range players {
		wg.Add(1)
		go func(player WarCraftLog.WCLPlayer) {
			defer wg.Done()
			rate.Wait(context.Background())
			log.Infof("Requesting %s-%s", player.Name, player.Server)

			if data := RequestPlayersInfo(player.Name, player.Server); data == nil {
				log.Infof("%s-%s remove from db", player.Name, player.Server)
				global.DB.Delete(&player)
			}

		}(player)
	}
	wg.Wait()

}
