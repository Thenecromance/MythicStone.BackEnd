package sync_playerservice

import "time"

// twoWeeksAgo returns the Unix timestamp in milliseconds for the time exactly two weeks ago from now.
func twoWeeksAgo() int64 {
	return time.Now().AddDate(0, 0, -14).UnixMilli() // 14 days ago
}
