package Repository

import "MythicStone/services/player/model"

type Character interface {
	GetByNameAndRealm(name, realm string) (*model.Character, error)
	GetByRoleId(roleId int) (*model.Character, error)
	GetByBattleNetId(battleNetId int) ([]*model.Character, error)
}
