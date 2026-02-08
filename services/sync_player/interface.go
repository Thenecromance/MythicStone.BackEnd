package sync_playerservice

import (
	"MythicStone/models/model"
	"context"
)

type syncMethods interface {
	prepare(ctx context.Context) error
	getSyncList(ctx context.Context) ([]*model.PrepareToSync, error)
}
