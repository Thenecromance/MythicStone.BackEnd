package Interface

import "net/http"

// Http Client Interface for remote requests
type IHttpClient interface {

	// Do Request
	Do(req *http.Request) (*http.Response, error)
}
