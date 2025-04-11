package locals

import (
	"MythicStone/v1/model/wow"
	"MythicStone/v1/storage/locals/cache"
	"MythicStone/v1/storage/locals/db"
	"MythicStone/v1/utils/log"
)

func StoreBlackList(info *wow.SuspendedPlayer) {
	db.SavePlayerBannedInfo(info)
}

func GetBanInfo(uid int, name string, slug string) *wow.SuspendedPlayer {
	bid := cache.GetPlayerBNetID(name, slug)
	if bid == 0 {
		log.Info("Get player BNetID from cache failed, try to get it from db")
		bid = db.GetPlayerBNetID(name, slug)
		if bid == 0 {
			log.Info("Get player BNetID from db failed")
			return nil
		}
	}

	return db.GetBannedInfo(uid, bid)
}

func GetBlackList(uid int) []*wow.SuspendedPlayer {
	return db.GetBlackList(uid)
}

func RemovePlayerFromBlackList(uid, bnetId int) bool {
	return db.RemovePlayerFromBlackList(uid, bnetId)
}
