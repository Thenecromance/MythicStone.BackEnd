package playerservice

import (
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Service struct {
	logger *zap.SugaredLogger
	db     *gorm.DB
}

func (s *Service) Player(ctx context.Context, name string, realm string) {}

func (s *Service) Equipment(ctx context.Context, name string, realm string) {}

func (s *Service) Statics(ctx context.Context, name string, realm string) {}

func (s *Service) BNetID(ctx context.Context, name string, realm string) {}

func (s *Service) RoleID(ctx context.Context, name string, realm string) {}
