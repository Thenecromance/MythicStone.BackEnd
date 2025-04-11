package playerService

import (
	"MythicStone/v1/utils/uid"
	"context"
)

func DefaultCtx() context.Context {
	ctx := context.WithValue(context.Background(), "trace_id", uid.NewUID())
	ctx = context.WithValue(ctx, TagUserExpireTime, 4)
	ctx = context.WithValue(ctx, TagBestScoreExpireTime, 4)

	return ctx
}
