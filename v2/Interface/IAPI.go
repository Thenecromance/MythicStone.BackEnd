package Interface

// API is a simple but easy to show the API routers
type API struct {
	Path    string  `json:"path,omitempty" gorm:"path"`
	Desc    string  `json:"desc,omitempty" gorm:"desc"`
	Method  string  `json:"method,omitempty" gorm:"method"`
	Handler Handler `json:"handler,omitempty" gorm:"handler"`
	Status  bool    `json:"status,omitempty" gorm:"status"`
}

type APIList []API

func (al *APIList) Add(api API) {
	*al = append(*al, api)
}
func (al *APIList) Remove(api API) {
	for i, a := range *al {
		if a.Path == api.Path {
			*al = append((*al)[:i], (*al)[i+1:]...)
			return
		}
	}
}

func (al *APIList) Get(path string) *API {
	for _, a := range *al {
		if a.Path == path {
			return &a
		}
	}
	return nil
}
