package ratedClientModule

import (
	"net/http"
	"sync"
)

type safeClient struct {
	cli  *http.Client
	lock sync.Mutex
}

func (sc *safeClient) Do(req *http.Request) (*http.Response, error) {
	sc.lock.Lock()
	defer sc.lock.Unlock()

	return sc.cli.Do(req)
}
