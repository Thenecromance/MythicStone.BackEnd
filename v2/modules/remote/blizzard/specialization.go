package blizzardModule

import (
	"context"
	"fmt"
)

type Specialization struct{}

func (Specialization) Index(ctx context.Context) []byte {
	path := "specialization/index"
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}

func (Specialization) Specialization(ctx context.Context, id int) []byte {
	path := fmt.Sprintf("specialization/%d", id)
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}
