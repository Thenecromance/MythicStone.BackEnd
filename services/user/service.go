// Path: user
package userservice

import (
	"MythicStone/Interface"
	storageModule "MythicStone/modules/storage"
	"context"
)

type Service struct {
	storage *storageModule.Module
	logger  Interface.Logger
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New() *Service {
	return &Service{}
}
