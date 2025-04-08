package ratedClientModule

import "golang.org/x/time/rate"

type clientFactory struct {
	clis     []*safeClient
	limiters []*rate.Limiter
}

func (cf *clientFactory) Client(limitType int) *safeClient {
	if limitType >= Count {
		return cf.clis[UnLimited]
	}
	return cf.clis[limitType]
}

func (cf *clientFactory) initialize() {

	// limiters initialize
	{
		cf.limiters = make([]*rate.Limiter, Count)
		// todo: use more simple way to create limiters
		cf.limiters[UnLimited] = rate.NewLimiter(rate.Inf, 1)
		cf.limiters[NetEase] = rate.NewLimiter(rate.Every(10), 1)    // 10 qps
		cf.limiters[Blizzard] = rate.NewLimiter(rate.Every(100), 1)  // 100 qps
		cf.limiters[WarCraftLog] = rate.NewLimiter(rate.Every(1), 1) // 10 qps
	}
}

func newFactory() *clientFactory {
	factory := &clientFactory{}
	factory.initialize()
	return factory

}
