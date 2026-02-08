package global

import "time"

const (
	Day           = 24 * time.Hour
	UserCacheTime = 4 * time.Hour // player's dao store the largest time in cache

	DungeonCacheTime   = 7 * Day       // dungeon cache time
	TopRatingCacheTime = 7 * Day       // top rating cache time
	RoleTokenCacheTime = 8 * time.Hour // role token cache time

	DTOCacheTime = 8 * time.Hour // dto cache time (for dto cache, we use 8 hours, which is the same as the role token cache time
)
