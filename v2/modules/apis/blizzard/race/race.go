package race

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

const path = "playable-race"

type RaceApi struct {
}

func (r *RaceApi) Index() {
	const sub = "index"
	req := helper.NewReqeust("GET", path, sub, "static")
}

func (r *RaceApi) Race(raceId int) {
	sub := "/" + strconv.FormatInt(i, 10)
	req := helper.NewReqeust("GET", path, sub, "static")
}
