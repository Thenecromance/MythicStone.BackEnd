package blizzardModule

import (
	"context"
	"fmt"
)

const (
	playableClassPath = "playable-class"
)

type PlayableClass string

func (PlayableClass) Index(ctx context.Context) []byte {
	path := playableClassPath + "/index"
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}

func (PlayableClass) Class(ctx context.Context, id int) []byte {
	path := fmt.Sprintf("%s/%d", playableClassPath, id)
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}
