package locals

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/wow/playerModel"
	"MythicStone/v1/storage/locals/cache"
	"MythicStone/v1/storage/locals/db"
)

func playerInfoKey(info *playerModel.PlayerInfo) string {
	return cache.PlayerInfoKey + ":" + info.Name + "-" + info.Realm
}

func PlayerExists(name, slug string) bool {
	if global.Redis != nil {
		return cache.PlayerInDB(name, slug)
	}
	return false
}

//-------------------- PlayerInfo --------------------

func StorePlayerInfo(info *playerModel.PlayerInfo) {
	if info == nil {
		return
	}

	if !PlayerExists(info.Name, info.Realm) {
		cache.StorePlayerInfo(info.Name, info.Realm, info.RoleID, info.BNetID)
	}
	go db.StorePlayerInfo(info)
}

func GetPlayerInfo(name, slug string) *playerModel.PlayerInfo {
	if PlayerExists(name, slug) {
		return db.GetPlayerInfoByName(name, slug)
	}
	return nil
}

func GetRoleInfo(roleID int) *playerModel.PlayerInfo {
	if roleID == 0 {
		return nil
	}
	return db.GetRoleInfo(roleID)
}

func GetPlayerRoleIDAndBNetID(name, slug string) (int, int) {
	if PlayerExists(name, slug) {
		if roleID, bNetID := cache.GetPlayerRoleIDAndBNetID(name, slug); roleID != 0 {
			return roleID, bNetID
		} else {
			return db.GetPlayerRoleIDAndBNetID(name, slug)
		}
	}
	return 0, 0
}

func GetPlayerRoleID(name, slug string) int {
	if PlayerExists(name, slug) {
		if id := cache.GetPlayerRoleID(name, slug); id != 0 {
			return id
		} else {
			return db.GetPlayerRoleID(name, slug)
		}
	}
	return 0
}

func GetPlayerBNetID(name, slug string) int {
	if PlayerExists(name, slug) {
		if id := cache.GetPlayerBNetID(name, slug); id != 0 {
			return id
		} else {
			return db.GetPlayerBNetID(name, slug)
		}
	}
	return 0
}

func GetPlayerInfoByName(name, slug string) *playerModel.PlayerInfo {
	if PlayerExists(name, slug) {
		return db.GetPlayerInfoByName(name, slug)
	}
	return nil
}

func GetPlayerListByBNetID(bNetID int) []*playerModel.PlayerInfo {
	return db.GetPlayerListByBNetID(bNetID)
}
