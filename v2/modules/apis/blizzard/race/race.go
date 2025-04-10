package race

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

const path = "playable-race"

type RaceApi struct {
}

// Index handles the race index endpoint request.
// It creates a new GET request for the static race data path.
func (r *RaceApi) Index() {
	const sub = "index"
	req := helper.NewReqeust("GET", path, sub, "static")
}

// Race retrieves race information from Blizzard API based on the provided race ID.
// It constructs a GET request to fetch static race data using the specified raceId parameter.
func (r *RaceApi) Race(raceId int) {
	sub := "/" + strconv.FormatInt(i, 10)
	req := helper.NewReqeust("GET", path, sub, "static")

}
