package Implplayer

import (
	"MythicStone/Converters/ServerConverter"
	ContextKey "MythicStone/global/Context"
	"MythicStone/model"
	"MythicStone/model/wow"
	"MythicStone/model/wow/playerModel"
	"MythicStone/routers/Response"
	"MythicStone/services/blackListService"
	"MythicStone/services/opScoreService"
	"MythicStone/services/playerService"
	"MythicStone/utils/log"
	"fmt"
	"github.com/gin-gonic/gin"
)

func PlayerBaseInfo(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	resp := Response.Response{}
	if (c.ShouldBind(&Input)) != nil {

		resp.Message = &Response.Message{
			Level: Response.Error,
			Msg:   "invalid input",
		}
		c.JSON(200, resp)
		return
	}

	//result := playerService.SearchPlayerByName(Input.Name, Input.Realm)
	//score := playerService.CurrentRoleScore(Input.Name, Input.Realm)

	data := playerService.GetPlayerInfo(playerService.DefaultCtx(), Input.Name, Input.Realm)
	if data == nil {
		resp.Message = &Response.Message{
			Level: Response.Error,
			Msg:   "player not found",
		}
		c.JSON(200, resp)
		return
	}

	if data.AllowToShow == false {
		resp.Message = &Response.Message{
			Level: Response.Caution,
			Msg:   "player not allowed to show",
		}
		c.JSON(200, resp)
		return
	}

	var response struct {
		Name      string `json:"name"`
		Realm     string `json:"realm"`
		Gender    bool   `json:"gender"`     // if true means this character is male
		Faction   bool   `json:"faction"`    // if true means this character is alliance
		Race      int    `json:"race"`       // race id
		Class     int    `json:"class"`      // class id
		Spec      int    `json:"spec"`       // spec id
		Level     int    `json:"level"`      // character level
		ItemLevel int    `json:"item_level"` // Equipment level

		BestRating    float32 `json:"best_rating"`     // if true means this character is allowed to login
		LastLoginTime int64   `json:"last_login_time"` // playerService last login time
		Rating        float32 `json:"rating"`          // Dungeon Score
		OpScore       float32 `json:"op_score"`        // Operation Score

		Link string `json:"link"` // wowhead link

		BannedInfo *wow.SuspendedPlayerResponse `json:"banned_info"`
	}

	response.Name = data.Name
	response.Realm = ServerConverter.SlugToName(data.Realm)
	response.Gender = data.Gender
	response.Faction = data.Faction
	response.Race = data.Race
	response.Class = data.Class
	response.Spec = data.Spec
	response.Level = data.Level
	response.ItemLevel = data.ItemLevel
	response.LastLoginTime = data.LastLoginTime
	response.Link = fmt.Sprintf("https://wow.blizzard.cn/character/#/%s/%s", ServerConverter.NameToSlug(Input.Realm), Input.Name)

	if score := playerService.GetPlayerDungeonScore(playerService.DefaultCtx(), Input.Name, Input.Realm); score != nil {
		response.Rating = score.Rating
	}

	if bScore := playerService.GetPlayerBestDungeonScore(playerService.DefaultCtx(), Input.Name, Input.Realm); bScore != nil {
		response.BestRating = float32(bScore.Rating)
	}

	if uData, ok := c.Get(ContextKey.UserID); ok {
		user := uData.(*model.User)
		banInfo := blackListService.PlayerIsInBlackList(user.ID, Input.Name, Input.Realm)
		if banInfo != nil {
			response.BannedInfo = &wow.SuspendedPlayerResponse{
				UserName: banInfo.UserName,
				Realm:    banInfo.Realm,
				Reason:   banInfo.Reason,
			}
		}
	}

	response.OpScore = opScoreService.GetPlayerOpScoreSummary(data.Name, Input.Realm)
	//白龙至尊-无尽之海
	resp.Data = response
	resp.Message = &Response.Message{
		Level: Response.Success,
		Msg:   "search success",
	}

	c.JSON(200, resp)
	return
}

func PlayerBestScore(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	if Input.Name == "" || Input.Realm == "" {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}

	result := playerService.GetPlayerBestDungeonScore(playerService.DefaultCtx(), Input.Name, Input.Realm)

	var response struct {
		Name   string  `json:"name"`
		Realm  string  `json:"realm"`
		Season int     `json:"season"`
		Score  float32 `json:"score"`
	}

	response.Name = Input.Name
	response.Realm = Input.Realm
	if result != nil {
		response.Season = result.Season
		response.Score = float32(result.Rating)
	}
	c.JSON(200, response)
}

func PlayerDungeonRating(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	if Input.Name == "" || Input.Realm == "" {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	log.Debug("Get player dungeon score", Input.Name, Input.Realm)
	result := playerService.GetPlayerDungeonScore(playerService.DefaultCtx(), Input.Name, Input.Realm)
	log.Debug("Get player dungeon score Compelete")
	type BestDungeon struct {
		DungeonId         int     `json:"dungeon_id"  `
		Season            int     `json:"season"`
		CompleteTimeStamp int64   `json:"completed_timestamp"`
		Duration          int     `json:"duration"`
		IsCompleted       bool    `json:"is_completed"`
		KeystoneLevel     int     `json:"keystone_level"`
		Rating            float32 `json:"rating"`
	}

	dungeons := make([]BestDungeon, 0)

	if result != nil && (result.DungeonScores != nil && len(result.DungeonScores) > 0) {

		for _, v := range result.DungeonScores {
			dungeons = append(dungeons, BestDungeon{
				DungeonId:         v.DungeonId,
				Season:            v.Season,
				CompleteTimeStamp: v.CompleteTimeStamp,
				Duration:          v.Duration,
				IsCompleted:       v.IsCompleted,
				KeystoneLevel:     v.KeystoneLevel,
				Rating:            v.Rating,
			})
		}
	}

	resp := Response.Response{}
	resp.Data = dungeons
	resp.Message = &Response.Message{
		Level: Response.Success,
		Msg:   "success",
	}
	c.JSON(200, resp)

}

func PlayerOpScore(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	if Input.Name == "" || Input.Realm == "" {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}

	result := opScoreService.GetPlayerOpScoreSummary(Input.Name, Input.Realm)
	var resp struct {
		Name  string  `json:"name"`
		Realm string  `json:"realm"`
		Score float32 `json:"op_score"`
	}
	resp.Name = Input.Name
	resp.Realm = Input.Realm
	resp.Score = result

	c.JSON(200, &resp)
}

func PlayerOpScoreDetail(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	if Input.Name == "" || Input.Realm == "" {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}

	result := opScoreService.GetPlayerOpScoreDetail(Input.Name, Input.Realm)
	var resp struct {
		Name    string               `json:"name"`
		Realm   string               `json:"realm"`
		Details *playerModel.OpScore `json:"details"`
	}
	resp.Name = Input.Name
	resp.Realm = Input.Realm
	resp.Details = result

	c.JSON(200, &resp)
}

func PlayerPeriodRating(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	if Input.Name == "" || Input.Realm == "" {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}

	result := playerService.GetPlayerThisWeekDungeonScore(playerService.DefaultCtx(), Input.Name, Input.Realm)

	type BestDungeon struct {
		DungeonId         int     `json:"dungeon_id"  `
		Season            int     `json:"season"`
		CompleteTimeStamp int64   `json:"completed_timestamp"`
		Duration          int     `json:"duration"`
		IsCompleted       bool    `json:"is_completed"`
		KeystoneLevel     int     `json:"keystone_level"`
		Rating            float32 `json:"rating"`
	}

	var data struct {
		Period   int           `json:"period"`
		Season   int           `json:"season"`
		Dungeons []BestDungeon `json:"dungeons"`
	}

	data.Period = result.Period
	data.Season = result.Season
	data.Dungeons = make([]BestDungeon, 0)
	for _, v := range result.Dungeons {
		data.Dungeons = append(data.Dungeons, BestDungeon{
			DungeonId:         v.DungeonId,
			Season:            v.Season,
			CompleteTimeStamp: v.CompleteTimeStamp,
			Duration:          v.Duration,
			IsCompleted:       v.IsCompleted,
			KeystoneLevel:     v.KeystoneLevel,
			Rating:            v.Rating,
		})
	}

	response := Response.Response{}
	response.Data = data
	response.Message = nil
	c.JSON(200, response)
}

func PlayerDetails(c *gin.Context) {

	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}

	//result := playerService.SearchPlayerByName(Input.Name, Input.Realm)
	//score := playerService.CurrentRoleScore(Input.Name, Input.Realm)

	ctx := playerService.DefaultCtx()
	info, best, thisWeek, roleScore := playerService.GetPlayerDetail(ctx, Input.Name, Input.Realm)

	link := fmt.Sprintf("https://www.wowhead.com/character/#/%s/%s", ServerConverter.NameToSlug(Input.Realm), Input.Name)
	resp := Response.PlayerResponse{
		Info:     info,
		Best:     best,
		ThisWeek: thisWeek,
		Current:  roleScore,
		Hero:     link,
	}
	c.JSON(200, &resp)
	return
}

func PlayerEquipment(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	if Input.Name == "" || Input.Realm == "" {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}

	ctx := playerService.DefaultCtx()
	info := playerService.GetPlayerInfo(ctx, Input.Name, Input.Realm)
	if info == nil {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	token := playerService.GetPlayerToken(ctx, Input.Name, Input.Realm)
	if token == "" {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}

	equips := playerService.GetPlayerEquipment(token).EquipmentItems

	c.JSON(200, equips)
}

func PlayerSpecialization(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	if Input.Name == "" || Input.Realm == "" {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}

	ctx := playerService.DefaultCtx()
	info := playerService.GetPlayerInfo(ctx, Input.Name, Input.Realm)
	if info == nil {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	token := playerService.GetPlayerToken(ctx, Input.Name, Input.Realm)
	if token == "" {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}

	specialization := playerService.GetPlayerSpecialization(token)

	c.JSON(200, specialization)
}
