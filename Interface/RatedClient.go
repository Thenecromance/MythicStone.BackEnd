package Interface

import "net/http"

type RatedClient interface {
	Do(req *http.Request) ([]byte, error)
}
