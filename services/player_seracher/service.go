// Path: player_seracher
package player_seracherservice

import (
	"MythicStone/Interface"
	"context"

	"gorm.io/gorm"
)

type Service struct {
	logger Interface.Logger
	reader *gorm.DB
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
