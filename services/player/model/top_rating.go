package playerservicemodel

import (
	"strconv"
	"time"
)

type TopRating struct {
	BNetID    int     `json:"bnet_id" gorm:"primaryKey;unique" `    // BNet ID of the player
	TopRoleID int     `json:"top_role_id" gorm:"primaryKey;unique"` // the role ID of the top rating
	Rating    float32 `json:"rating"`                               // the top rating of the player
}

func (t *TopRating) Key() string {
	return "top_rating:" + strconv.Itoa(t.BNetID)
}
func (t *TopRating) TTL() time.Duration {
	return time.Hour * 24 // store for 1 day ?  not decided yet
}
