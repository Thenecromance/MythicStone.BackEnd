package blizzardModule

import (
	"fmt"
)

const (
	playableClassPath = "playable-class"
)

type PlayableClass string

func (PlayableClass) Index() []byte {
	path := playableClassPath + "/index"
	nspc := "static"
	return requestHandler(path, nspc)
}

func (PlayableClass) Class(id int) []byte {
	path := fmt.Sprintf("%s/%d", playableClassPath, id)
	nspc := "static"
	return requestHandler(path, nspc)
}
