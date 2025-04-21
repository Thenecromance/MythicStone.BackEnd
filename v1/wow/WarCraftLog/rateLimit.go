package WarCraftLog

import (
	"MythicStone/v1/utils/log"
	"sync"
	"time"
)

type rate struct {
	lock      sync.RWMutex
	limit     int
	spend     float32
	resetTime int // seconds
}

func (r *rate) waitRate() {
	r.lock.RLock()
	defer r.lock.RUnlock()
	// means the rate limit is not set
	if r.limit == 0 { // first time request skip the wait
		log.Info("Rate limit is not set, no need to wait")
		return
	}
	if r.spend >= float32(r.limit)-200 {
		log.Infof("reached the rate limit, waiting for %s reset ", time.Duration(r.resetTime)*time.Second)
		time.Sleep(time.Duration(r.resetTime+5) * time.Second) // due to reset time is not accurate, so add 5 seconds to prevent the 429 code
	}

	r.spend = 0

}
func (r *rate) updateRateLimitData(data RateLimitData) {
	r.lock.Lock()
	defer r.lock.Unlock()
	r.limit = data.LimitPerHour
	r.spend = data.PointsSpentThisHour
	r.resetTime = data.PointsResetIn

	log.Infof("Rate limit data updated: limit=%d, spend=%f, resetTime=%d", r.limit, r.spend, r.resetTime)
}
