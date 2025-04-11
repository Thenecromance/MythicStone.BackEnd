package db

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/playerModel"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

/*
PlayerInfo
*/

func StorePlayerInfo(info *playerModel.PlayerInfo) {
	Debug("store player info",
		global.DB.Clauses(clause.OnConflict{
			UpdateAll: true}).Create(info),
	)

}

func GetPlayerInfoByName(name, slug string) *playerModel.PlayerInfo {
	var player playerModel.PlayerInfo

	global.DB.Where("name = ? and realm = ?", name, slug).Find(&player)

	Debug(fmt.Sprintf("Search player info %s-%s", name, slug),
		global.DB.Where("name = ? and realm = ?", name, slug).First(&player))
	return &player
}

func GetRoleInfo(roleID int) *playerModel.PlayerInfo {
	var player playerModel.PlayerInfo
	Debug(fmt.Sprintf("Search player info by roleID %d", roleID),
		global.DB.Where("role_id = ?", roleID).First(&player))
	return &player
}

func GetPlayerRoleIDAndBNetID(name, slug string) (int, int) {
	var player playerModel.PlayerInfo
	Debug("Get player roleID and BNetID",
		global.DB.Where("name = ? and realm = ?", name, slug).First(&player))
	return player.RoleID, player.BNetID
}

func GetPlayerRoleID(name, slug string) int {
	var player playerModel.PlayerInfo
	Debug("Get player roleID",
		global.DB.Where("name = ? and realm = ?", name, slug).First(&player))
	return player.RoleID
}

func GetPlayerBNetID(name, slug string) int {
	var player playerModel.PlayerInfo
	Debug("Get player BNetID",
		global.DB.Where("name = ? and realm = ?", name, slug).First(&player))
	return player.BNetID
}

func GetPlayerListByBNetID(bNetID int) []*playerModel.PlayerInfo {
	var roleIds []*playerModel.PlayerInfo
	global.DB.Model(&playerModel.PlayerInfo{}).Where("b_net_id = ?", bNetID).Find(&roleIds)

	return roleIds
}

/*
PlayerToken
*/

func StorePlayerToken(token *playerModel.PlayerToken) {
	Debug("store player token",
		global.DB.Clauses(clause.OnConflict{
			UpdateAll: true}).Create(token))
}

func GetPlayerToken(roleID int) playerModel.PlayerToken {
	var token playerModel.PlayerToken
	Debug(fmt.Sprintf("Get player token %d", roleID),
		global.DB.Where("role_id = ?", roleID).First(&token))
	return token
}

/*
BestScore
*/

func StorePlayerBestScore(score *playerModel.BestScore) {
	Debug("store player best score",
		global.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "b_net_id"}, {Name: "season"}},
			DoUpdates: clause.Assignments(map[string]interface{}{"rating": gorm.Expr("GREATEST(rating, ?)", score.Rating)}),
		}).Create(score))
}

func GetPlayerBestScore(bNetId int) *playerModel.BestScore {
	var score playerModel.BestScore

	Debug(fmt.Sprintf("Get player best score %d", bNetId),
		global.DB.Where("b_net_id = ?", bNetId).First(&score))
	return &score
}

func GetRoleBestDungeon(roleID int) *playerModel.PeriodBestDungeon {
	var score playerModel.PeriodBestDungeon

	Debug(fmt.Sprintf("Get player best score this week %d", roleID),
		global.DB.Where("role_id = ? and season = ?", roleID, global.CurrentSeason).First(&score))
	return &score
}

/*
OpScore
*/

func GetPlayerDungeonScore(roleId int) (result *playerModel.RoleDungeonScoreSummary) {

	var score []*playerModel.RoleDungeonScore
	Debug(fmt.Sprintf("Get player score %d", roleId),
		global.DB.Where("role_id = ?", roleId).Find(&score))

	if len(score) == 0 {
		return nil
	}
	result = &playerModel.RoleDungeonScoreSummary{}
	result.RoleID = score[0].RoleID
	result.Updated = score[0].Updated
	result.DungeonScores = make([]*playerModel.DungeonScoreBase, 0, len(score))

	var roleRating map[int]float32
	roleRating = make(map[int]float32)

	for _, v := range score {
		//result.Rating += v.DungeonScore.Rating
		roleRating[v.DungeonScore.DungeonId] = max(v.DungeonScore.Rating, roleRating[v.DungeonScore.DungeonId]) // get the max rating of the same dungeon
		result.DungeonScores = append(result.DungeonScores, &v.DungeonScore.DungeonScoreBase)
	}
	result.Rating = 0
	for _, v := range roleRating {
		result.Rating += v
	}

	return result

}

func SavePlayerDungeonScore(summary *playerModel.RoleDungeonScoreSummary) {
	var score []*playerModel.RoleDungeonScore
	for _, v := range summary.DungeonScores {
		s := &playerModel.RoleDungeonScore{
			RoleID: summary.RoleID,
		}
		s.DungeonScoreBase = *v
		s.Updated = summary.Updated
		score = append(score, s)
	}

	Debug("store player score",
		global.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "role_id"}, {Name: "dungeon_id"}, {Name: "is_completed"}}, // the same role_id, season, period will be updated
			UpdateAll: true}).Create(score))

}

func GetPlayerAllSummary() []playerModel.PlayerInfo {
	var players []playerModel.PlayerInfo
	Debug("Get all player summary",
		global.DB.Find(&players))
	return players
}

func StorePlayerPeriodBestDungeon(score []*playerModel.PeriodBestDungeon) {
	Debug("store player period best rating",
		global.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "role_id"}, {Name: "dungeon_id"}, {Name: "period"}, {Name: "is_completed"}}, // the same role_id, season, period will be updated
			UpdateAll: true,
		}).Create(score))
}

func GetPlayerPeriodBestDungeon(roleID int) []*playerModel.PeriodBestDungeon {
	var scores []*playerModel.PeriodBestDungeon
	Debug("Get player period best rating",
		global.DB.Where("role_id = ? and season = ? and period = ?", roleID, global.SeasonId, global.PeriodID).Find(&scores))
	return scores
}
