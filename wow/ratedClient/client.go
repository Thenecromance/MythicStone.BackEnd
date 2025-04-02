package ratedClient

import (
	"golang.org/x/time/rate"
	"net/http"
	"sync"
)

var (
	clis     []*safeClient
	limiters []*rate.Limiter
)

type safeClient struct {
	cli  *http.Client
	lock sync.Mutex
}

func init() {
	initLimiters()
	initClients()
}
func initClients() {
	clis = make([]*safeClient, EOF)
	clis[UnLimited] = &safeClient{cli: &http.Client{}}
	clis[NetEase] = &safeClient{cli: &http.Client{}}
	clis[Blizzard] = &safeClient{cli: &http.Client{}}
	clis[WarCraftLog] = &safeClient{cli: &http.Client{}}
}

func initLimiters() {
	limiters = make([]*rate.Limiter, EOF)
	limiters[UnLimited] = rate.NewLimiter(rate.Inf, 1)
	limiters[NetEase] = rate.NewLimiter(rate.Every(10), 1)    // 10 qps
	limiters[Blizzard] = rate.NewLimiter(rate.Every(100), 1)  // 100 qps
	limiters[WarCraftLog] = rate.NewLimiter(rate.Every(1), 1) // 10 qps
}

func (sc *safeClient) Do(req *http.Request) (*http.Response, error) {
	sc.lock.Lock()
	defer sc.lock.Unlock()

	return sc.cli.Do(req)
}

func Do(req *http.Request, limitType int) (*http.Response, error) {
	if limiters[limitType] != nil {
		if err := limiters[limitType].Wait(req.Context()); err != nil {
			return nil, err
		}
	}
	return clis[limitType].Do(req)
}
