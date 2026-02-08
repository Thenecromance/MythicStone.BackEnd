package sys_models

const (
	Free = iota // User role type
	Premium
	Moderator
	Admin // Admin role type
)

type User struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement;comment:用户ID"`
	UserName string `json:"user_name" gorm:"unique;not null;comment:用户名"`       // Unique username
	Email    string `json:"email" gorm:"unique;not null;comment:用户邮箱"`         // Unique email address
	Password string `json:"password" gorm:"not null;comment:用户密码"`             // Password, should be hashed
	RoleType int    `json:"role_type" gorm:"default:0;comment:用户角色类型"`       // Role type, e.g., 0 for user, 1 for admin
	Created  int64  `json:"created" gorm:"autoCreateTime:second;comment:创建时间"` // Creation timestamp
	Updated  int64  `json:"updated" gorm:"autoUpdateTime:second;comment:更新时间"` // Update timestamp
}

type UserDTO struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement;comment:用户ID"`
	UserName string `json:"user_name" gorm:"unique;not null;comment:用户名"` // Unique username
	Email    string `json:"email" gorm:"unique;not null;comment:用户邮箱"`   // Unique email address
	RoleType int    `json:"role_type" gorm:"default:0;comment:用户角色类型"` // Role type, e.g., 0 for user, 1 for admin
}
