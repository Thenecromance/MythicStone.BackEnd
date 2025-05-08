package playerservice

import (
	"MythicStone/v2/models/game_models"
	cnModule "MythicStone/v2/modules/remote/cn"
	storageModule "MythicStone/v2/modules/storage"
	converterservice "MythicStone/v2/services/converter"
	"MythicStone/v2/services/player/model"
	"context"
	"fmt"
	"github.com/bluele/gcache"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Service struct {
	logger    *zap.SugaredLogger
	api       *cnModule.Module
	converter *converterservice.Service
	storage   *storageModule.Module

	poLRU        gcache.Cache // import lru to make the search cost from ~1ms to ~180µs (if data already in local cache)
	playerDTOLRU gcache.Cache // import lru to make the search cost from ~1ms to ~180µs (if data already in local cache)
}

func (s *Service) requestPlayerSummary(ctx context.Context, name, realm string) (c *model.Character) {
	var wg sync.WaitGroup
	c = &model.Character{}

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

func (s *Service) playerPO(ctx context.Context, name, realm string) (po *model.Character) {

	// try to get from cache first
	val, err := s.poLRU.Get(fmt.Sprintf("%s-%s", name, realm))
	if err == nil {
		s.logger.Debugf("player %s %s found in cache", name, realm)
		return val.(*model.Character)
	}

	defer func() {
		if po != nil {
			s.poLRU.SetWithExpire(fmt.Sprintf("%s-%s", name, realm), po, 8*time.Hour) // cache for 8 hours
		}
	}()

	//po = &model.Character{}

	// search in db or redis cache first
	// if not found, call api

	// load from local data storage system
	po = func(name, realm string) (target *model.Character) {
		target = &model.Character{}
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
	}(name, realm)
	if po != nil {
		s.logger.Debugf("player %s %s found in cache", name, realm)
		return po
	}

	s.logger.Debugf("player %s %s not found in local, try to request from remote", name, realm)
	po = s.requestPlayerSummary(ctx, name, realm)
	if po == nil {
		s.logger.Infof("player %s %s not found", name, realm)
		return nil
	}

	s.logger.Infof("player %s %s requested from remote", name, realm)
	if err := s.storage.Store(ctx, po); err != nil {
		s.logger.Errorf("error storing object: %v", err)
	}

	return po
}

func (s *Service) Player(ctx context.Context, name string, realm string) (summary *model.CharacterDTO) {
	// precheck invalid name and realm
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return
	}

	if obj, err := s.playerDTOLRU.Get(fmt.Sprintf("%s-%s", name, realm)); err == nil {
		s.logger.Debugf("player %s %s found in cache", name, realm)
		return obj.(*model.CharacterDTO)
	}

	// time profiler
	start := time.Now()
	defer s.logger.Debugf("Request  %s %s summary cost time %v", name, realm, time.Since(start))
	s.logger.Debugf("Request  %s %s summary", name, realm)

	po := s.playerPO(ctx, name, realm)
	if po == nil {
		return nil
	}

	dto := po.ToDTO()
	s.playerDTOLRU.SetWithExpire(fmt.Sprintf("%s-%s", name, realm), dto, 1*time.Hour) // cache for 8 hours

	return dto
}

func (s *Service) Equipment(ctx context.Context, name string, realm string) (equip *game_models.Equipment) {
	po := s.playerPO(ctx, name, realm)
	if po == nil {
		return nil
	}
	token := po.Token

	s.logger.Debugf("Request  %s %s equipment", name, realm)
	equip, err := s.api.Equipments(ctx, token)
	if err != nil {
		s.logger.Errorf("error getting equipment: %v", err)
	}
	return

}

func (s *Service) Statics(ctx context.Context, name string, realm string) (statics *game_models.Statistics) {
	po := s.playerPO(ctx, name, realm)
	if po == nil {
		return nil
	}
	token := po.Token

	s.logger.Debugf("Request  %s %s equipment", name, realm)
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
	po := s.playerPO(ctx, name, realm)
	if po == nil {
		s.logger.Warnf("player %s %s not found", name, realm)
		return -1
	}
	return po.BNetId
}

func (s *Service) RoleID(ctx context.Context, name string, realm string) int {
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return -1
	}
	po := s.playerPO(ctx, name, realm)
	if po == nil {
		s.logger.Warnf("player %s %s not found", name, realm)
		return -1
	}
	return po.RoleId
}
