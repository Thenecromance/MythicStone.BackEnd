package blizzardModule

import (
	"context"
	"fmt"
)

const (
	playableRacePath = "playable-race"
)

type PlayableRace struct {
}

func (pr PlayableRace) Index(ctx context.Context) []byte {
	path := playableRacePath + "/index"
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}

func (PlayableRace) Race(ctx context.Context, id int) []byte {
	path := fmt.Sprintf("%s/%d", playableRacePath, id)
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}
