package playerModel

import "MythicStone/v1/model"

type PlayerToken struct {
	RoleID int    `gorm:"primaryKey"` // player name
	Token  string // player token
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
	Rating        float32 `json:"rating"`          // player rating
	AllowToShow   bool    `json:"allow"`           // if true means this character is allowed to login
	LastLoginTime int64   `json:"last_login_time"` // player last login time
}

type PlayerInfo struct {
	RoleID int `json:"role_id" gorm:"primaryKey"` // character role id
	BNetID int `json:"bnet_id" gorm:"index"`      // battle net id
	PlayerBaseInfo
	model.Timer
}
