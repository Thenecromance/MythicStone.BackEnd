package race

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/modules/apis/blizzard/helper"
	"net/http"
	"sync"
)

const path = "playable-race"

type RaceApi struct {
	authLock  *sync.RWMutex
	doRequest func(*http.Request) string
	logger    Interface.ILogger
}

func (r *RaceApi) Init(authLock *sync.RWMutex, handler func(*http.Request) string, logger Interface.ILogger) {
	r.authLock = authLock
	r.doRequest = handler
	r.logger = logger
}

// Index handles the race index endpoint request.
// It creates a new GET request for the static race data path.
func (r *RaceApi) Index() string {
	const sub = "index"
	req := helper.NewReqeust("GET", path, sub, "static")
	return r.doRequest(req)
}

// Race retrieves race information from Blizzard API based on the provided race ID.
// It constructs a GET request to fetch static race data using the specified raceId parameter.
func (r *RaceApi) Race(raceId int) {
	// sub := "/" + strconv.FormatInt(i, 10)
	// req := helper.NewReqeust("GET", path, sub, "static")

}
