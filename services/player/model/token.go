package playerservicemodel

import (
	"strings"
	"time"
)

type RoleToken struct {
	Name    string `json:"name" gorm:"primaryKey;unique; index"`     // Name of the token, usually the role name
	Realm   string `json:"realm" gorm:"primaryKey;unique; index"`    // Realm of the token, used for uniqueness
	RoleID  int    `json:"role_id" gorm:"primaryKey;unique; index "` // Role ID of the token
	Token   string `json:"token" gorm:"index"`                       // Token for the role
	Created int64  `gorm:"autoCreateTime:milli;<-:create" redis:"-"`
	Updated int64  `gorm:"autoUpdateTime:milli;<-" redis:"-"`
}

func (t *RoleToken) Key() string {
	builder := strings.Builder{} // Use a strings.Builder to reduce allocations
	builder.WriteString("role_token:")
	builder.WriteString(t.Name)
	builder.WriteString("-")
	builder.WriteString(t.Realm)
	return builder.String()
	//return "role_token:" + t.Name + "-" + t.Realm // 4 allocations, 2 for string and 2 for the dash
}

func (t *RoleToken) TTL() time.Duration {
	return time.Hour * 8 // store for 8 hours, this is the time that token is valid
}
