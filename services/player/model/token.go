package playerservicemodel

import (
	"strconv"
	"time"
)

type RoleToken struct {
	RoleID  int    `json:"role_id" gorm:"primaryKey;unique; index "` // Role ID of the token
	Token   string `json:"token" gorm:"index"`                       // Token for the role
	Created int64  `gorm:"autoCreateTime:milli" redis:"-"`
	Updated int64  `gorm:"autoUpdateTime:milli" redis:"-"`
}

func (t *RoleToken) Key() string {
	return "role_token:" + strconv.Itoa(t.RoleID)
}

func (t *RoleToken) TTL() time.Duration {
	return time.Hour * 8 // store for 8 hours, this is the time that token is valid
}
