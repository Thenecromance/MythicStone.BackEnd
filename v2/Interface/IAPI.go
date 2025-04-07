package Interface

type API struct {
	Path    string  `json:"path,omitempty" gorm:"path"`
	Desc    string  `json:"desc,omitempty" gorm:"desc"`
	Method  string  `json:"method,omitempty" gorm:"method"`
	Handler Handler `json:"handler,omitempty" gorm:"handler"`
	Status  bool    `json:"status,omitempty" gorm:"status"`
}

type APIList []API
