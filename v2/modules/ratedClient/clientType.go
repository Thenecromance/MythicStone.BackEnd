package ratedClientModule

import (
	"time"

	"golang.org/x/time/rate"
)

// Each client has a different rate limit, so need to be separated
const (
	Unlimited = iota
	Blizzard
	NetEase
	Count
)

var (
	// no limited rate
	UnlimitedRate = rate.NewLimiter(rate.Inf, 0)
	// 36000 Request/Hour
	BlizzardRate = rate.NewLimiter(rate.Every(1*time.Second), 10)
	NetEaseRate  = rate.NewLimiter(rate.Every(1*time.Second), 1)
)

func getLimiter(cliType int) *rate.Limiter {
	switch cliType {
	case Blizzard:
		return BlizzardRate
	case NetEase:
		return NetEaseRate
	default:
		return UnlimitedRate
	}
}
