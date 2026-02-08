package plugin

type Table struct {
	Name    string `json:"name"`    // 表名
	Current int    `json:"current"` // 当前版本
	Top     int    `json:"top"`     // 最新版本
}

type Server struct {
	Tables map[string][]*Table `json:"tables"` // 表名和表结构
}
