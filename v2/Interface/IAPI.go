package Interface

// API represents an API endpoint with its metadata and handler.
type API struct {
	// Path is the URL path of the API endpoint.
	Path string `json:"path,omitempty" gorm:"path"`
	// Desc provides a description of the API endpoint.
	Desc string `json:"desc,omitempty" gorm:"desc"`
	// Method is the HTTP method (e.g., GET, POST) for the API endpoint.
	Method string `json:"method,omitempty" gorm:"method"`
	// Handler is the function that handles requests to the API endpoint.
	Handler Handler `json:"handler,omitempty" gorm:"handler"`
	// Status indicates whether the API endpoint is active.
	Status bool `json:"status,omitempty" gorm:"status"`
}

// APIList is a collection of API endpoints.
type APIList []API

// Add appends a new API to the list.
func (al *APIList) Add(api API) {
	*al = append(*al, api)
}

// Remove deletes an API from the list by its path.
func (al *APIList) Remove(api API) {
	for i, a := range *al {
		if a.Path == api.Path {
			*al = append((*al)[:i], (*al)[i+1:]...)
			return
		}
	}
}

// Get retrieves an API from the list by its path.
func (al *APIList) Get(path string) *API {
	for _, a := range *al {
		if a.Path == path {
			return &a
		}
	}
	return nil
}
