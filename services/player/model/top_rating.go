package playerservicemodel

import (
	"strconv"
	"time"
)

type TopRating struct {
	BNetID    int     `json:"bnet_id" gorm:"primaryKey;unique" ` // BNet ID of the player
	MaxRating float32 `json:"rating"`                            // the top rating of the player
	Created   int64   `gorm:"autoCreateTime:milli" redis:"-"`
	Updated   int64   `gorm:"autoUpdateTime:milli" redis:"-"`
}

func (t *TopRating) Key() string {
	return "top_rating:" + strconv.Itoa(t.BNetID)
}
func (t *TopRating) TTL() time.Duration {
	return time.Hour * 24 * 7 // store for 1 day ?  not decided yet
}
