package db

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm/clause"
)

func RequestANewUser() *model.User {
	usr := &model.User{}
	global.DB.Where("has_been_used = ?", false).First(&usr)
	return usr
}

func MarkUIDInUse(user *model.User) {
	user.HasBeenUsed = true

	global.DB.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Save(&user)
}

func GetUserByUUID(uuid string) *model.User {
	usr := &model.User{}
	if err := global.DB.Where("uuid = ?", uuid).First(&usr).Error; err != nil {
		return nil
	}
	return usr
}

func CreateBatchesUsers(newUserCount int) []*model.User {
	var users = make([]*model.User, newUserCount)
	for i := 0; i < newUserCount; i++ {
		users[i] = &model.User{
			UUID:        uuid.NewV4().String(),
			HasBeenUsed: false,
			RoleLevel:   0,
		}
	}
	return users
}
