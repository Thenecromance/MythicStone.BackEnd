package playerModel

import "MythicStone/model"

type PlayerToken struct {
	RoleID int    `gorm:"primaryKey"` // playerService name
	Token  string // playerService token
	model.Timer
}

type PlayerBaseInfo struct {
	Name          string  `json:"name" gorm:"index"`
	Realm         string  `json:"realm" gorm:"index"`
	Gender        bool    `json:"gender"`          // if true means this character is male
	Faction       bool    `json:"faction"`         // if true means this character is alliance
	Race          int     `json:"race"`            // race id
	Class         int     `json:"class"`           // class id
	Spec          int     `json:"spec"`            // spec id
	Level         int     `json:"level"`           // character level
	ItemLevel     int     `json:"item_level"`      // Equipment level
	Rating        float32 `json:"rating"`          // playerService rating
	AllowToShow   bool    `json:"allow"`           // if true means this character is allowed to login
	LastLoginTime int64   `json:"last_login_time"` // playerService last login time
}

type PlayerInfo struct {
	RoleID int `json:"role_id" gorm:"primaryKey"` // character role id
	BNetID int `json:"bnet_id" gorm:"index"`      // battle net id
	PlayerBaseInfo
	model.Timer
}
