package global

import "time"

const (
	Day            = 24 * time.Hour
	UserCacheTimer = 4 * time.Hour // player's dao store the largest time in cache

	DungeonCacheTimer = 7 * Day // dungeon cache time
)
