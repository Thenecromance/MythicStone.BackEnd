package blizzardModule

import "fmt"

const (
	playableRacePath = "playable-race"
)

type PlayableRace struct {
}

func (pr PlayableRace) Index() []byte {
	path := playableRacePath + "/index"
	nspc := "static"
	return requestHandler(path, nspc)
}

func (PlayableRace) Race(id int) []byte {
	path := fmt.Sprintf("%s/%d", playableRacePath, id)
	nspc := "static"
	return requestHandler(path, nspc)
}
