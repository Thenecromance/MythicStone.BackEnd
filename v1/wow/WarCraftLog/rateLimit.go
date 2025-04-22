package WarCraftLog

import (
	"MythicStone/v1/utils/log"
	"sync"
	"time"
)

type rate struct {
	lock                sync.Mutex
	limitPerHour        int
	pointsSpentThisHour float32
	pointsResetIn       int // seconds
	resetTime           time.Time
}

func (r *rate) waitRate() {
	r.lock.Lock()
	defer r.lock.Unlock()

	// If the rate limit is not set, skip the wait
	if r.limitPerHour == 0 {
		log.Debug("Rate limit is not set, no need to wait")
		return
	}

	// Check if the points spent have reached the limit
	if r.pointsSpentThisHour >= float32(r.limitPerHour) {
		waitDuration := time.Until(r.resetTime)
		if waitDuration > 0 {
			log.Infof("Rate limit reached, waiting for %s until reset", waitDuration)
			time.Sleep(waitDuration)
		}

		// Reset the rate limit after waiting
		r.pointsSpentThisHour = 0
		r.resetTime = time.Now().Add(time.Duration(r.pointsResetIn) * time.Second)
	}
}

func (r *rate) updateRateLimitData(data RateLimitData) {
	r.lock.Lock()
	defer r.lock.Unlock()

	r.limitPerHour = data.LimitPerHour
	r.pointsSpentThisHour = data.PointsSpentThisHour
	r.pointsResetIn = data.PointsResetIn
	r.resetTime = time.Now().Add(time.Duration(data.PointsResetIn) * time.Second)

	log.Infof("Rate limit data updated: limitPerHour=%d, pointsSpentThisHour=%f, pointsResetIn=%d", r.limitPerHour, r.pointsSpentThisHour, r.pointsResetIn)
}

func (r *rate) forceStop() {
	r.lock.Lock()
	defer r.lock.Unlock()
	if r.limitPerHour == 0 {
		r.pointsResetIn = 600
		r.pointsSpentThisHour = float32(r.limitPerHour)
		r.resetTime = time.Now().Add(600 * time.Second)
	} else {
		r.pointsSpentThisHour = float32(r.limitPerHour)
	}

	log.Infof("Rate limit data force stopped: pointsSpentThisHour=%f , reset in : %s", r.pointsSpentThisHour, r.pointsResetIn)
}
