package playerModel

import "MythicStone/v1/model"

/*
al l struct in this file shouldn't be store in any db only for response the data usage in the server
*/

type RoleDungeonScoreSummary struct {
	RoleID int `json:"role_id"`
	RoleDungeonScoreSummaryBase
	model.Timer
}
type RoleDungeonScoreSummaryBase struct {
	Rating        float32             `json:"rating"`
	DungeonScores []*DungeonScoreBase `json:"dungeon_scores"`
}
type BNetDungeonScoreSummary struct {
	BNetID        int                 `json:"bnet_id"`
	DungeonScores []*DungeonScoreBase `json:"dungeon_scores"`

	model.Timer
}
