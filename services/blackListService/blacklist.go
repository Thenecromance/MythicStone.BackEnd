package blackListService

import (
	"MythicStone/Converters/ServerConverter"
	"MythicStone/model/wow"
	"MythicStone/storage/locals"
)

func PlayerIsInBlackList(uid int, name, realm string) *wow.SuspendedPlayer {
	slug := ServerConverter.NameToSlug(realm)
	result := locals.GetBanInfo(uid, name, slug)
	return result
}

func AddPlayerToBlackList(uid, bnetId int, UserName, Realm, reason string, expireTime int64) bool {
	data := wow.SuspendedPlayer{
		BNetID:   bnetId,
		ClientID: uid,

		ExpireTime: expireTime,
	}
	data.UserName = UserName
	data.Realm = Realm
	data.Reason = reason

	locals.StoreBlackList(&data)
	return true
}

func GetBlackList(uid int) []*wow.SuspendedPlayer {
	return locals.GetBlackList(uid)
}

func RemovePlayerFromBlackList(uid, bnetId int) bool {
	return locals.RemovePlayerFromBlackList(uid, bnetId)
}
