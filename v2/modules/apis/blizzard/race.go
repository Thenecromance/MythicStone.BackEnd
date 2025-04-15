package blizzardModule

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
