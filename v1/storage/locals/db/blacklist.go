package db

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow"
	"fmt"
	"gorm.io/gorm/clause"
)

func GetBannedInfo(userID int, bid int) *wow.SuspendedPlayer {
	info := wow.SuspendedPlayer{}
	Debug("get player banned info",
		global.DB.Where(
			"(client_id = 0 OR client_id = ?) AND b_net_id = (?)", userID,
			bid).First(&info))

	if info.BNetID == 0 {
		return nil
	}
	return &info
}

func SavePlayerBannedInfo(info *wow.SuspendedPlayer) {
	Debug("store player banned info",
		global.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "client_id"}, {Name: "b_net_id"}}, // need to check the user id and bnet id
			UpdateAll: false}).Create(info))
}

func GetBlackList(uid int) []*wow.SuspendedPlayer {

	var result []*wow.SuspendedPlayer
	Debug(fmt.Sprintf("Get black list by user id %d", uid),
		global.DB.Where("client_id = ?", uid).Find(&result))

	return result
}

func RemovePlayerFromBlackList(uid, bnetId int) bool {
	result := &wow.SuspendedPlayer{
		ClientID: uid,
		BNetID:   bnetId,
	}

	Debug("Remove player from black list",
		global.DB.Delete(result))

	return true
}
