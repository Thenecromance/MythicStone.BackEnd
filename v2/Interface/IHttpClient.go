package Interface

import "net/http"

// IHttpClient defines an interface for making HTTP requests.
type IHttpClient interface {
	// Do sends an HTTP request and returns an HTTP response or an error.
	Do(req *http.Request) (*http.Response, error)
}
