package locals

import (
	"MythicStone/v1/model"
	"MythicStone/v1/storage/locals/db"
)

func ClientRequestNewUID() string {
	user := db.RequestANewUser()
	if user != nil {
		db.MarkUIDInUse(user)
		return user.UUID
	}

	return ""
}

func UserLevel(uuid string) int {
	if uuid == "" {
		return -1
	}
	user := db.GetUserByUUID(uuid)
	if user != nil {
		return user.RoleLevel
	}
	return -1
}

func CreateBatchesUsers(newUserCount int) {
	_ = db.CreateBatchesUsers(newUserCount)
	return
}

func GetUser(uuid string) *model.User {
	if uuid == "" {
		return nil
	}
	return db.GetUserByUUID(uuid)
}

func UserValid(uuid string) bool {
	if uuid == "" {
		return false
	}
	user := db.GetUserByUUID(uuid)
	if user != nil {
		return true
	}
	return false
}
