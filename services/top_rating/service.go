// Path: top_rating
package top_ratingservice

import (
	"MythicStone/Interface"
	"context"
)

type Service struct {
	logger Interface.Logger
}

func (s *Service) onStart(ctx context.Context) error {
	s.logger.Info("initialize top_rating service")
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	s.logger.Info("stop top_rating service")
	return nil
}

func New() *Service {
	return &Service{}
}
