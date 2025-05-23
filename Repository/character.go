package Repository

import "MythicStone/services/player/model"

// Character defines the data access methods related to game characters.
type Character interface {
	// GetByNameAndRealm retrieves a character by its name and realm.
	// name: character name
	// realm: server/realm name
	// Returns a pointer to Character and an error if any.
	GetByNameAndRealm(name, realm string) (*model.Character, error)

	// GetByRoleId retrieves a character by its role ID.
	// roleId: unique role ID
	// Returns a pointer to Character and an error if any.
	GetByRoleId(roleId int) (*model.Character, error)

	// GetByBattleNetId retrieves all characters associated with a BattleNet ID.
	// battleNetId: BattleNet account ID
	// Returns a slice of pointers to Character and an error if any.
	GetByBattleNetId(battleNetId int) ([]*model.Character, error)
}
