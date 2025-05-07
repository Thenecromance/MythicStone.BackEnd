package playerservice

import (
	model "MythicStone/v2/models/game_models"
	cnModule "MythicStone/v2/modules/remote/cn"
	storageModule "MythicStone/v2/modules/storage"
	"context"
	"time"

	"go.uber.org/zap"
)

type Service struct {
	logger  *zap.SugaredLogger
	api     *cnModule.Module
	storage *storageModule.Module
}

func (s *Service) Player(ctx context.Context, name string, realm string) (summary *model.Summary) {
	if name == "" || realm == "" {
		s.logger.Error("name or realm is empty")
		return
	}

	start := time.Now()
	defer s.logger.Debugf("Request Player %s %s summary cost time %v", name, realm, time.Since(start))
	s.logger.Debugf("Request Player %s %s summary", name, realm)

	// search in db or redis cache first
	// if not found, call api
	{
		target := &model.Summary{}
		target.CharacterSummary.Name = name
		target.CharacterSummary.Realm.Slug = realm
		exists, err := s.storage.Has(ctx, target)
		if err != nil {
			s.logger.Errorf("error checking existence: %v", err)
			return nil
		}
		if exists {
			s.storage.Get(ctx, target)
			s.logger.Debugf("player %s %s found in cache", name, realm)
			summary = target
			return
		}
	}

	// if not found, call api
	s.logger.Debugf("request Url is %s", name)
	summary, err := s.api.CharacterSummary(ctx, name, realm)
	if err != nil {
		return
	}
	if !summary.Allow {
		s.logger.Info("player %s is not allowed show", name)
		return
	}

	s.storage.Store(ctx, summary)

	return
}

func (s *Service) Equipment(ctx context.Context, name string, realm string) (equip *model.Equipment) {
	summary := s.Player(ctx, name, realm)
	if summary == nil {
		return nil
	}
	token := summary.Token

	s.logger.Debugf("Request Player %s %s equipment", name, realm)
	equip, err := s.api.Equipments(ctx, token)
	if err != nil {
		s.logger.Errorf("error getting equipment: %v", err)
	}
	return

}

func (s *Service) Statics(ctx context.Context, name string, realm string) (statics *model.Statistics) {
	summary := s.Player(ctx, name, realm)
	if summary == nil {
		return nil
	}
	token := summary.Token

	s.logger.Debugf("Request Player %s %s equipment", name, realm)
	statics, err := s.api.Static(ctx, token)
	if err != nil {
		s.logger.Errorf("error getting equipment: %v", err)
	}
	return
}

func (s *Service) BNetID(ctx context.Context, name string, realm string) int {
	// s.storage.Get(ctx , )
	// todo: this part data need to request from other api, so need to be handled in a new way

	return -1
}

func (s *Service) RoleID(ctx context.Context, name string, realm string) int {
	return -1
}
