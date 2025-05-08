package playerservice

import (
	model "MythicStone/v2/models/game_models"
	cnModule "MythicStone/v2/modules/remote/cn"
	storageModule "MythicStone/v2/modules/storage"
	converterservice "MythicStone/v2/services/converter"
	"MythicStone/v2/services/player/dao"
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Service struct {
	logger    *zap.SugaredLogger
	api       *cnModule.Module
	converter *converterservice.Service
	storage   *storageModule.Module
}

func (s *Service) requestPlayerSummary(ctx context.Context, name, realm string) (c *dao.Character) {
	var wg sync.WaitGroup
	c = &dao.Character{}

	wg.Add(2)
	go func() {
		defer wg.Done()
		slug := s.converter.ServerNameToSlug(realm)
		summary, err := s.api.CharacterSummary(ctx, name, slug)
		if err != nil {
			s.logger.Errorf("error getting summary: %v", err)
			return
		}

		c.Name = summary.CharacterSummary.Name
		c.Realm = summary.CharacterSummary.Realm.Slug
		c.Level = summary.CharacterSummary.Level
		c.LastLoginTimestamp = summary.CharacterSummary.LastLoginTimestamp
		c.AverageItemLevel = summary.CharacterSummary.AverageItemLevel
		c.EquippedItemLevel = summary.CharacterSummary.EquippedItemLevel
		c.Allow = summary.Allow
		c.Token = summary.Token

		if c.Allow {
			dungeons, err := s.api.KeyStone(ctx, c.Token)
			if err != nil {
				s.logger.Errorf("error getting keystone: %v", err)
				return
			}

			if dungeons != nil {
				c.Rating = dungeons.Rating()
			} else {
				c.Rating = 0
			}
		}

	}()
	go func() {
		defer wg.Done()
		bid, rid, err := s.api.BidAndRoleId(ctx, name, realm)
		if err != nil {
			s.logger.Errorf("error getting bid and role id: %v", err)
			return
		}

		c.RoleId = rid
		c.BNetId = bid
	}()

	wg.Wait()

	return
}

func (s *Service) Player(ctx context.Context, name string, realm string) (summary *dao.Character) {
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return
	}

	start := time.Now()
	defer s.logger.Debugf("Request Player %s %s summary cost time %v", name, realm, time.Since(start))
	s.logger.Debugf("Request Player %s %s summary", name, realm)

	summary = &dao.Character{}

	// search in db or redis cache first
	// if not found, call api

	tryLoadFromLocal := func(name, realm string) (target *dao.Character) {
		target = &dao.Character{}
		slug := s.converter.ServerNameToSlug(realm)
		target.Name = name
		target.Realm = slug
		exists, err := s.storage.Has(ctx, target)

		// hope this block code will never be triggered
		if err != nil {
			s.logger.Errorf("error checking existence: %v", err)
			return nil
		}

		if exists {
			if err = s.storage.Get(ctx, target); err != nil {
				s.logger.Errorf("error getting object: %v", err)
				return nil
			}
			s.logger.Debugf("player %s %s found in cache", name, realm)

			return
		}
		return nil
	}
	summary = tryLoadFromLocal(name, realm)
	if summary != nil {
		s.logger.Debugf("player %s %s found in cache", name, realm)
		return summary
	}

	// if not found, call api
	s.logger.Debugf("request Url is %s", name)

	summary = s.requestPlayerSummary(ctx, name, realm)
	if summary == nil {
		return
	}

	if err := s.storage.Store(ctx, summary); err != nil {
		s.logger.Errorf("error storing object: %v", err)
	}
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
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return -1
	}
	summary := s.Player(ctx, name, realm)
	if summary == nil {
		s.logger.Warnf("player %s %s not found", name, realm)
		return -1
	}
	return summary.BNetId
}

func (s *Service) RoleID(ctx context.Context, name string, realm string) int {
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return -1
	}
	summary := s.Player(ctx, name, realm)
	if summary == nil {
		s.logger.Warnf("player %s %s not found", name, realm)
		return -1
	}
	return summary.RoleId
}
