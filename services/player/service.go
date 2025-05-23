package playerservice

import (
	"MythicStone/Interface"
	"MythicStone/helper"
	"MythicStone/models/game_models"
	storageModule "MythicStone/modules/storage"
	"MythicStone/modules/system/Events"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	"MythicStone/services/player/model"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/bluele/gcache"
)

type Service struct {
	logger    Interface.Logger
	api       *cnModule.Module
	converter *converterservice.Service
	storage   *storageModule.Module
	event     *Events.Module

	poLRU        gcache.Cache // import lru to make the search cost from ~1ms to ~180µs (if data already in local cache)
	playerDTOLRU gcache.Cache // import lru to make the search cost from ~1ms to ~180µs (if data already in local cache)
}

func (s *Service) requestPlayerSummary(ctx context.Context, name, realm string) (c *model.Character) {
	var wg sync.WaitGroup
	c = &model.Character{}
	ccsummary := &game_models.CCBaseSummary{}
	var err error
	wg.Add(2)

	// get the summary from bnet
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

		c.Class = summary.CharacterSummary.CharacterClass.Id
		c.Spec = s.converter.SpecNameToId(summary.CharacterSummary.ActiveSpec.Name)
		c.Race = s.converter.RaceNameToId(summary.CharacterSummary.Race.Name)

		if !c.Allow {
			return
		}

		dungeons, err := s.api.KeyStone(ctx, c.Token)
		if err != nil || dungeons == nil {
			s.logger.Errorf("error getting keystone: %v", err)
			return
		}

		c.Rating = dungeons.Rating()
		if len(dungeons.BestRuns) == 0 {
			s.logger.Warnf("no best runs found for %s-%s", name, realm)
			return
		}
		// from here we might can get new players from 0 ~ 32
		for _, dungeon := range dungeons.BestRuns {
			for _, m := range dungeon.Members {
				if m.Character.Name == name && m.Character.Realm.Slug == slug {
					continue
				}
				go s.event.Publish(context.Background(), "sync.player", helper.BuildPlayerShortCut(m.Character.Name, m.Character.Realm.Slug))
			}
		}
	}()
	// get the bnet id and role id
	go func() {
		defer wg.Done()
		ccsummary, err = s.api.SummaryFromCC(ctx, name, s.converter.ServerSlugToName(realm))
		if err != nil {
			s.logger.Errorf("error getting bid and role id: %v", err)
			return
		}

		c.RoleId, _ = strconv.Atoi(ccsummary.RoleId)
		c.BNetId = ccsummary.BnetId
	}()

	wg.Wait()

	if !c.Allow && ccsummary != nil && ccsummary.BnetId != 0 {
		c.Rating = 0
		c.Name = ccsummary.RoleName
		c.Level = ccsummary.RoleLevel
		c.Realm = ccsummary.ServerSlug
		c.Class = ccsummary.CharacterClassId
		c.Spec = ccsummary.ActiveSpecId
		c.Race = ccsummary.RaceId
		c.LastLoginTimestamp = 1 // to avoid the player not found
		c.AverageItemLevel = 0
		c.EquippedItemLevel = 0
		c.Allow = false
		c.Token = ""
	}

	return
}

func (s *Service) requestPlayerSummaryWithoutBId(ctx context.Context, role *model.Character) {

	summary, err := s.api.CharacterSummary(ctx, role.Name, role.Realm)
	if err != nil {
		s.logger.Errorf("error getting summary: %v", err)
		return
	}

	role.Name = summary.CharacterSummary.Name
	role.Realm = summary.CharacterSummary.Realm.Slug
	role.Level = summary.CharacterSummary.Level
	role.LastLoginTimestamp = summary.CharacterSummary.LastLoginTimestamp
	role.AverageItemLevel = summary.CharacterSummary.AverageItemLevel
	role.EquippedItemLevel = summary.CharacterSummary.EquippedItemLevel
	role.Allow = summary.Allow
	role.Token = summary.Token
	role.Class = summary.CharacterSummary.CharacterClass.Id
	role.Spec = s.converter.SpecNameToId(summary.CharacterSummary.ActiveSpec.Name)
	role.Race = s.converter.RaceNameToId(summary.CharacterSummary.Race.Name)

	if role.Allow {
		dungeons, err := s.api.KeyStone(ctx, role.Token)
		if err != nil {
			s.logger.Errorf("error getting keystone: %v", err)
			return
		}

		if dungeons != nil {
			role.Rating = dungeons.Rating()
		} else {
			role.Rating = 0
		}
	}

}

func (s *Service) summaryNeedToUpdate(po *model.Character) bool {
	// check if the summary need to be updated
	if po.Updated == 0 {
		s.logger.Debugf("%s-%s not found in cache", po.Name, po.Realm)
		return true
	}

	now := time.Now().UnixMilli()
	if now-po.Updated > 1000*60*60*8 { // 8 hours
		s.logger.Debugf("%s-%s found in cache but need to update now %d %d", po.Name, po.Realm, now, po.Updated)
		return true
	}

	// check if the summary need to be updated
	s.logger.Debugf("%s-%s don't need to be updated", po.Name, po.Realm)
	return false
}

func (s *Service) playerPO(ctx context.Context, name, realm string) (po *model.Character) {
	po = nil // prevent nil pointer dereference

	defer func() {
		if po != nil {
			s.poLRU.SetWithExpire(helper.BuildPlayerShortCut(name, realm), po, 8*time.Hour) // cache for 8 hours
		}
	}()

	/*	// todo : temp disable request from cache
		// search in db or redis cache first
		// if not found, call api
		if false */
	// try to get from cache first
	{
		if val, err := s.poLRU.Get(helper.BuildPlayerShortCut(name, realm)); err == nil {
			if val != nil && !s.summaryNeedToUpdate(val.(*model.Character)) {
				s.logger.Debugf("%s-%s found in cache", name, realm)
				po = val.(*model.Character)
			} else {
				s.logger.Debugf("%s-%s found in cache but need to update, remove it", name, realm)
				s.poLRU.Remove(helper.BuildPlayerShortCut(name, realm)) // remove the expired cache
			}
		}

		// not found in memory, try to get from storage system
		if po == nil {
			po = func(name, realm string) (target *model.Character) {
				target = &model.Character{}
				slug := s.converter.ServerNameToSlug(realm)
				target.Name = name
				target.Realm = slug
				exists, err := s.storage.Has(ctx, target) // try to load from redis first then sql

				// hope this block code will never be triggered
				if err != nil {
					s.logger.Errorf("error checking existence: %v", err)
					return nil
				}

				if !exists {
					return nil
				}

				if err := s.storage.Get(ctx, target); err != nil {
					s.logger.Errorf("error getting object: %v", err)
					return nil
				}
				s.logger.Debugf("%s-%s found in cache", name, realm)

				return
			}(name, realm)
		}
	}

	// if still not found , try to get from remote
	if po == nil {
		s.logger.Debugf("%s-%s not found in local, try to request from remote", name, realm)
		po = s.requestPlayerSummary(ctx, name, realm)
		if po == nil { // player not found
			s.logger.Infof("%s-%s not found", name, realm)
			return nil // just return
		}

		// request failed, don't need to be stored
		if po.BNetId == 0 || po.LastLoginTimestamp == 0 {
			s.logger.Infof("%s-%s invalid", name, realm)
			return nil // wrong data, don't need to be stored
		}
		// store the object to local storage
		go func() {
			if err := s.storage.Store(ctx, po); err != nil {
				s.logger.Errorf("error storing object: %v", err)
			}
		}()

	} else if s.summaryNeedToUpdate(po) {
		// exists in, but need to update
		// data exists in local storage, check if need to update
		s.requestPlayerSummaryWithoutBId(ctx, po) // update without bnet id
		// store the object to local storage
		go func() {
			if err := s.storage.Store(ctx, po); err != nil {
				s.logger.Errorf("error storing object: %v", err)
			}
		}()
	}

	return po
}

func (s *Service) buildPlayerDTO(ctx context.Context, po *model.Character) (dto *model.CharacterDTO) {
	dto = po.ToDTO()

	other, err := po.FindOtherUsers(ctx, s.storage.GetDB())

	dto.Realm = s.converter.ServerSlugToName(po.Realm)
	dto.Class = s.converter.ClassIdToName(po.Class)
	dto.Spec = s.converter.SpecIdToName(po.Spec)
	dto.Race = s.converter.RaceIdToName(po.Race)

	if err != nil {
		s.logger.Errorf("error getting other users: %v", err)
		return // return the original dto
	}
	if len(other) == 0 {
		s.logger.Warnf("something goes wrong with searching %s-%s,  'other' value should not be 0 or nil", po.Name, po.Realm)
		return // return the original dto
	}

	// role in db, but might not be the user's main role
	mainRole := other[0] // due to the sql order by rating desc, so just take the first one this value must be the highest rating
	/*if s.summaryNeedToUpdate(mainRole) {
		s.logger.Debugf("%s-%s found in cache but need to update", mainRole.Name, mainRole.Realm)
		mainRole = s.playerPO(ctx, mainRole.Name, mainRole.Realm)
	}*/
	// just set the current role's rating as the top rating
	// although the current dto's rating is top rating, to avoid bugs in the future, change to TopRating
	if mainRole != nil && dto.TopRating < mainRole.Rating { // to avoid if the player's data in db is lower than the current role
		dto.TopRating = mainRole.Rating
	}

	return
}

func (s *Service) tryToFindPlayerInMemory(ctx context.Context, name, realm string) (*model.CharacterDTO, error) {
	// try to find in memory
	obj, err := s.playerDTOLRU.Get(helper.BuildPlayerShortCut(name, realm))
	if obj == nil {
		return nil, fmt.Errorf("player not found in memory")
	}
	return obj.(*model.CharacterDTO), err
}

func (s *Service) Player(ctx context.Context, name string, realm string) (summary *model.CharacterDTO) {
	// precheck invalid name and realm
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return
	}

	// try to find in memory
	if obj, err := s.tryToFindPlayerInMemory(ctx, name, realm); err == nil {
		s.logger.Debugf("%s-%s found in cache", name, realm)
		return obj
	}

	s.logger.Debugf("Request  %s-%s summary", name, realm)

	po := s.playerPO(ctx, name, realm)
	if po == nil {
		return nil
	}

	/*// todo: temp disable request top rating system running
	return nil*/
	//dto := po.ToDTO()
	dto := s.buildPlayerDTO(ctx, po)

	s.playerDTOLRU.SetWithExpire(helper.BuildPlayerShortCut(name, realm), dto, 1*time.Hour) // cache for 8 hours
	return dto
}

type RealmData struct {
	Current float32
	Top     float32
}
type PlayerData map[string]RealmData     // 玩家名 -> 分数数据
type MythicStoneDB map[string]PlayerData // 服务器名 -> 玩家数据

func (s *Service) BuildLuaTable(ctx context.Context) {
	var allplayers []model.Character
	LuaTableType := make(MythicStoneDB)
	s.storage.GetDB().Where("level  =80 and allow =1").Find(&allplayers)
	cnt := len(allplayers)
	/*for i, player := range allplayers {
		d := s.buildPlayerDTO(ctx, &player)
		s.logger.Infof("generate player:%s -%s (%d/%d)", player.Name, player.Realm, i, cnt)
		LuaTableType[player.Realm] = make(PlayerData)
		LuaTableType[player.Realm][player.Name] = RealmData{
			Current: d.Rating,
			Top:     d.TopRating,
		}
	}*/

	for i, player := range allplayers {
		d := s.buildPlayerDTO(ctx, &player)
		//for i := 0; i < 100; i++ {
		//d := s.buildPlayerDTO(ctx, &allplayers[i])
		fmt.Printf("\rProgress: %d/%d", i, cnt)
		if LuaTableType[d.Realm] == nil {
			LuaTableType[d.Realm] = make(PlayerData)
		}
		LuaTableType[d.Realm][d.Name] = RealmData{
			Current: d.Rating,
			Top:     d.TopRating,
		}

	}
	buf, _ := json.Marshal(LuaTableType)
	os.WriteFile("data.lua", buf, 0644)
}

func (s *Service) Equipment(ctx context.Context, name string, realm string) (equip *game_models.Equipment) {
	po := s.playerPO(ctx, name, realm)
	if po == nil {
		return nil
	}
	token := po.Token

	s.logger.Debugf("Request  %s-%s equipment", name, realm)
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

	s.logger.Debugf("Request  %s-%s equipment", name, realm)
	statics, err := s.api.Static(ctx, token)
	if err != nil {
		s.logger.Errorf("error getting equipment: %v", err)
	}
	return
}

/*
func (s *Service) BNetID(ctx context.Context, name string, realm string) int {
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return -1
	}

	if po := s.playerPO(ctx, name, realm); po == nil {
		s.logger.Warnf("%s-%s not found", name, realm)
		return -1
	} else {
		return po.BNetId
	}
}

func (s *Service) RoleID(ctx context.Context, name string, realm string) int {
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return -1
	}
	po := s.playerPO(ctx, name, realm)
	if po == nil {
		s.logger.Warnf("%s-%s not found", name, realm)
		return -1
	}
	return po.RoleId
}
*/
