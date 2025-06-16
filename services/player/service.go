package playerservice

import (
	"MythicStone/Interface"
	"MythicStone/enum"
	"MythicStone/enum/contextTag"
	"MythicStone/global"
	"MythicStone/helper"
	"MythicStone/models/game_models"
	"MythicStone/models/model"
	"MythicStone/modules/storage"
	"MythicStone/modules/system/Events"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	psm "MythicStone/services/player/model"
	"MythicStone/services/state_machine"
	"MythicStone/services/top_rating"
	"context"
	"errors"
	"fmt"
	"github.com/bytedance/sonic"
	"github.com/dgraph-io/ristretto/v2"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm/clause"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	logger    Interface.Logger
	api       *cnModule.Module
	converter *converterservice.Service
	storage   storage.Storage
	event     *Events.Module
	period    *periodservice.Service

	topRating *top_rating.Service
	stm       *state_machine.Service

	playerDTOPool  *ristretto.Cache[string, CompressedDTO]
	dungeonDTOPool *ristretto.Cache[string, CompressedDTO]
	periodDTOPool  *ristretto.Cache[string, CompressedDTO]

	summaryGroup       singleflight.Group
	bestDungeonGroup   singleflight.Group
	periodDungeonGroup singleflight.Group

	//roleState sync.Map
}

// requestPlayerSummary retrieves player summary information from the API.
//
// Parameters:
//   - ctx: context.Context - the context for the API request.
//   - name: string - the name of the character.
//   - realm: string - the realm (server) name.
//
// Returns:
//   - *model.Character: player character data or nil if request fails.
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
			ctx = context.WithValue(ctx, contextTag.PlayerSearchError, contextTag.PlayerErrorFailedToSearch)
			s.logger.Warnf("error getting summary: %v", err)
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
			ctx = context.WithValue(ctx, contextTag.PlayerSearchError, contextTag.PlayerErrorNotAllowed) // mark the player not found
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
				// event support, publish the player search event
				//go s.event.Publish(context.Background(), global.PlayerSearchByNameEvent, helper.BuildPlayerShortCut(m.Character.Name, m.Character.Realm.Slug))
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

// requestPlayerSummaryWithoutBId updates an existing character model by re-fetching summary data
// from the API when the BattleNet ID is already known.
//
// Parameters:
//   - ctx: context.Context - the context for the API request.
//   - role: *model.Character - the existing character model to update.
func (s *Service) requestPlayerSummaryWithoutBId(ctx context.Context, role *model.Character) {

	summary, err := s.api.CharacterSummary(ctx, role.Name, role.Realm)
	if errors.Is(err, cnModule.ErrorRoleNotAllowed) {
		s.logger.Errorf("error getting summary: %v", err)
		s.stm.SetRoleState(role.Name, role.Realm, enum.StateNotAllowed) // mark the player not found
		return
	}
	if errors.Is(err, cnModule.ErrorResponseNotFound) {
		s.stm.SetRoleState(role.Name, role.Realm, enum.StateNotExists)
		return
	} else if errors.Is(err, cnModule.ErrorResponseCodeNotZero) {
		s.stm.SetRoleState(role.Name, role.Realm, enum.StateNeedToUpdate) // mark the player not allowed
		return
	}
	if summary == nil {
		s.logger.Warnf("summary is nil for %s-%s", role.Name, role.Realm)
		s.stm.SetRoleState(role.Name, role.Realm, enum.StateNotExists) // mark the player not found
		return
	}
	if summary.Allow == false {
		s.logger.Warnf("character summary is nil for %s-%s", role.Name, role.Realm)
		s.stm.SetRoleState(role.Name, role.Realm, enum.StateNotAllowed)
		return
	} else {
		s.stm.SetRoleState(role.Name, role.Realm, enum.StateReady) // mark the player normal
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

// summaryNeedToUpdate checks whether the player summary in cache needs to be refreshed.
// It returns true if the summary has never been updated or is older than 8 hours.
//
// Parameters:
//   - po: *model.Character - the player character model to check.
//
// Returns:
//   - bool: true if an update is needed, false otherwise.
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

func (s *Service) updateTopRating(ctx context.Context, po *model.Character) {
	// update the top rating in storage
	if po.BNetId == 0 {
		return
	}
	_ = s.topRating.GetTopRating(po.BNetId, po.Rating) // get the top rating from storage
	//topRating := &psm.TopRating{
	//	BNetID: po.BNetId,
	//}
	//s.storage.Get(ctx, topRating.Key(), topRating) // get the top rating from storage
	//if topRating.MaxRating < po.Rating {           // if the top rating is lower than the current role's rating, we need to update it
	//	topRating.MaxRating = po.Rating // update the top rating
	//	if err := s.storage.Set(ctx, topRating.Key(), topRating, global.TopRatingCacheTime); err != nil {
	//		s.logger.Errorf("error storing top rating: %v", err)
	//	} else {
	//		s.logger.Debugf("updated top rating for %s-%s to %f", po.Name, po.Realm, po.Rating)
	//	}
	//}
}
func (s *Service) updateRoleToken(ctx context.Context, po *model.Character) {
	// update the role token in storage
	if po.RoleId == 0 || po.Token == "" {
		return
	}
	roleToken := &psm.RoleToken{
		Name:   po.Name,
		Realm:  po.Realm,
		RoleID: po.RoleId,
	}
	s.storage.Get(ctx, roleToken.Key(), roleToken) // get the role token from storage
	if roleToken.Token == "" {                     // if the role token is not found, we need to update it
		roleToken.Token = po.Token // update the role token
		if err := s.storage.Set(ctx, roleToken.Key(), roleToken, global.RoleTokenCacheTime); err != nil {
			s.logger.Errorf("error storing role token: %v", err)
		} else {
			s.logger.Debugf("updated role token for %s-%s to %s", po.Name, po.Realm, po.Token)
		}
	}
}

// PlayerPO retrieves a player's character data, first attempting to load from cache/storage,
// and if necessary, falling back to a remote API request.
//
// Parameters:
//   - ctx: context.Context - the context for the API/storage operations.
//   - name: string - the character's name.
//   - realm: string - the realm (server) name.
//
// Returns:
//   - *model.Character: the player character data or nil if not available.
func (s *Service) playerPO(ctx context.Context, name, realm string) (po *model.Character) {
	po = nil // prevent nil pointer dereference

	// try to get from cache first
	// not found in memory, try to get from storage system

	//state := s.stm.GetRoleState(name, realm)
	//s.logger.Infof("%s-%s state is :%s", name, realm, s.stateToString(state))
	//if state != psm.NeedToUpdate &&
	//	state != psm.NotInDB &&
	//	state != psm.NotExists { // 3 of these state must be updated from remote server , no matter it's need to update or not( need token)
	//	po = func(name, realm string) (target *model.Character) {
	//		target = &model.Character{}
	//		slug := s.converter.ServerNameToSlug(realm)
	//		target.Name = name
	//		target.Realm = slug
	//		// exists, err := s.storage.Exists(ctx, target) // try to load from redis first then sql
	//		//err := s.storage.Get(ctx, target.Key(), target)
	//
	//		// now just directly query the database
	//		err := s.storage.GetDB().(*gorm.DB).Where("name = ? AND realm = ?", name, slug).First(target).Error
	//
	//		/*	db := s.storage.GetDB().(*gorm.DB)
	//			db.Model(target).Where("name = ? AND realm = ?", name, slug).First(target)*/
	//
	//		// hope this block code will never be triggered
	//		if err != nil {
	//			s.logger.Debugf("player %s-%s not found in local storage, error: %v", name, realm, err)
	//			return nil
	//		}
	//
	//		// another check to avoid wrong data
	//		if target.BNetId == 0 && target.RoleId == 0 {
	//			return nil
	//		}
	//
	//		return
	//	}(name, realm)
	//}
	//
	//storeToLocal := func() {
	//	if s.stm.GetRoleState(name, realm) == psm.Updating {
	//		s.logger.Debugf("%s-%s is updating, skip storing to local", name, realm)
	//		return // don't store if the player is updating
	//
	//	}
	//	if err := s.storage.Set(ctx, po.Key(), po, global.UserCacheTime); err != nil {
	//		s.logger.Errorf("error storing object: %v", err)
	//	}
	//
	//	s.updateTopRating(ctx, po) // update the top rating if the player is new or has a new role
	//	//s.updateRoleToken(ctx, po) // update the role token if the player is new or has a new role
	//}
	//
	//if po == nil { // player's data not found in local
	//	s.logger.Debugf("%s-%s not found in local, try to request from remote", name, realm)
	//	po = s.requestPlayerSummary(ctx, name, realm) // reqeust with bid and role  id
	//	if po == nil {                                // player not found
	//		s.logger.Debugf("%s-%s not found", name, realm)
	//		s.setRoleState(name, realm, psm.NotExists)
	//		return nil // just return
	//	}
	//
	//	// request failed, don't need to be stored
	//	if po.BNetId == 0 || po.LastLoginTimestamp == 0 {
	//		s.logger.Infof("%s-%s invalid", name, realm)
	//		s.setRoleState(name, realm, psm.NotExists)
	//		return nil // wrong data, don't need to be stored
	//	}
	//	s.setRoleState(name, realm, psm.Normal) // mark the player normal
	//	// store the object to local storage
	//	go storeToLocal()
	//
	//} else if s.summaryNeedToUpdate(po) { // data need to be updated
	//	s.logger.Debugf("%s-%s found in local storage, but need to update", po.Name, po.Realm)
	//	// data exists in local storage, check role need to update or not
	//	go func() {
	//		s.requestPlayerSummaryWithoutBId(ctx, po) // update without bnet id
	//
	//		// update the new data to local storage
	//		storeToLocal()
	//	}()
	//}

	state := s.stm.GetRoleState(name, realm)

	if state == enum.StateReady { // 3 of these state must be updated from remote server , no matter it's need to update or not( need token)
		po = func(name, realm string) (target *model.Character) {
			target = &model.Character{}
			slug := s.converter.ServerNameToSlug(realm)
			target.Name = name
			target.Realm = slug
			// exists, err := s.storage.Exists(ctx, target) // try to load from redis first then sql
			//err := s.storage.Get(ctx, target.Key(), target)

			// now just directly query the database
			err := s.storage.GetDB().(*gorm.DB).Where("name = ? AND realm = ?", name, slug).First(target).Error

			/*	db := s.storage.GetDB().(*gorm.DB)
				db.Model(target).Where("name = ? AND realm = ?", name, slug).First(target)*/

			// hope this block code will never be triggered
			if err != nil {
				s.logger.Debugf("player %s-%s not found in local storage, error: %v", name, realm, err)
				return nil
			}

			// another check to avoid wrong data
			if target.BNetId == 0 && target.RoleId == 0 {
				return nil
			}

			return
		}(name, realm)
	}

	storeToLocal := func() {
		if s.stm.GetRoleState(name, realm) == enum.StateUpdating {
			s.logger.Debugf("%s-%s is updating, skip storing to local", name, realm)
			return // don't store if the player is updating
		}
		if err := s.storage.Set(ctx, po.Key(), po, global.UserCacheTime); err != nil {
			s.logger.Errorf("error storing object: %v", err)
		}
		s.updateTopRating(ctx, po) // update the top rating if the player is new or has a new role
		//s.updateRoleToken(ctx, po) // update the role token if the player is new or has a new role
	}

	if po == nil || s.summaryNeedToUpdate(po) { // player's data not found in local
		s.logger.Debugf("%s-%s not found in local storage, try to request from remote", name, realm)
		po = s.requestPlayerSummary(ctx, name, realm) // reqeust with bid and role  id
		if po == nil {                                // player not found
			s.logger.Debugf("%s-%s not found", name, realm)
			s.stm.SetRoleState(name, realm, enum.StateNotExists)
			return nil // just return
		}
		// request failed, don't need to be stored
		if po.BNetId == 0 || po.LastLoginTimestamp == 0 {
			s.logger.Infof("%s-%s invalid", name, realm)
			s.stm.SetRoleState(name, realm, enum.StateNotExists)
			return nil // wrong data, don't need to be stored
		}
		if po.Allow == false {
			s.stm.SetRoleState(name, realm, enum.StateNotAllowed) // mark the player not allowed
		} else {
			s.stm.SetRoleState(name, realm, enum.StateReady) // mark the player normal
		}
		// store the object to local storage
		go storeToLocal() //sync to database
	}

	return po
}

// BuildPlayerDTO creates a Data Transfer Object (DTO) for the player with additional enhanced data.
//
// Parameters:
//   - ctx: context.Context - for database operations.
//   - po: *model.Character - the player character data to convert.
//
// Returns:
//   - *model.CharacterDTO: the player DTO.
func (s *Service) buildPlayerDTO(ctx context.Context, po *model.Character) (dto *model.CharacterDTO) {
	dto = po.ToDTO()

	dto.Realm = s.converter.ServerSlugToName(po.Realm)
	dto.Class = s.converter.ClassIdToName(po.Class)
	dto.Spec = s.converter.SpecIdToName(po.Spec)
	dto.Race = s.converter.RaceIdToName(po.Race)

	/*target := psm.TopRating{
		BNetID: po.BNetId, // search required
	}
	s.storage.Get(ctx, target.Key(), &target) // get the top rating from storage*/

	dto.TopRating = s.topRating.GetTopRating(po.BNetId, po.Rating) // get the top rating from storage
	return
}

func (s *Service) Player(ctx context.Context, name string, realm string) (summary *model.CharacterDTO) {
	// precheck invalid name and realm
	if name == "" || realm == "" {
		s.logger.Warn("name or realm is empty")
		return
	}

	s.logger.Debugf("Request  %s-%s summary", name, realm)

	realm = s.converter.ServerSlugToName(realm)

	// the most waste time function, and we know a core problem with high concurrency will be made the data wrong? why?
	po := s.playerPO(ctx, name, realm)
	if po == nil {
		//ctx = context.WithValue(ctx, contextTag.PlayerSearchError, contextTag.PlayerErrorNotFound)
		return nil
	}

	/*// todo: temp disable request top rating system running
	return nil*/
	//dto := po.ToDTO()
	dto := s.buildPlayerDTO(ctx, po)

	//s.playerDTOLRU.SetWithExpire(helper.BuildPlayerShortCut(name, realm), dto, 1*time.Hour) // cache for 8 hours
	return dto
}

func (s *Service) Equipment(ctx context.Context, name string, realm string) (equip *game_models.Equipment) {
	po := s.playerPO(ctx, name, realm)
	if po == nil || po.Token == "" {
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
	if po == nil || po.Token == "" {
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

func (s *Service) PlayerBestDungeons(ctx context.Context, name string, realm string) (dungeons []*model.BestDungeonHistory) {
	po := s.playerPO(ctx, name, realm)
	if po == nil || po.Token == "" {
		return nil
	}
	token := po.Token

	bestDungeons := make([]*model.BestDungeonHistory, 0, 10)

	db := s.storage.GetDB().(*gorm.DB)
	db.Where("role_id = ? ", po.RoleId).Find(&bestDungeons)

	updateBestDungeon := func() {
		d, err := s.api.KeyStone(ctx, token)
		if errors.Is(err, cnModule.ErrorRoleNotAllowed) {
			s.logger.Errorf("error getting summary: %v", err)
			s.stm.SetRoleState(name, realm, enum.StateNotAllowed) // mark the player not found
			return
		}
		if errors.Is(err, cnModule.ErrorResponseNotFound) {
			s.stm.SetRoleState(name, realm, enum.StateNotExists)
			return
		} else if errors.Is(err, cnModule.ErrorResponseCodeNotZero) {
			s.stm.SetRoleState(name, realm, enum.StateNotExists) // mark the player not allowed
			return
		}

		s.stm.SetRoleState(name, realm, enum.StateReady) // mark the player normal

		if d != nil && len(d.BestRuns) > 0 {
			for _, dungeon := range d.BestRuns {
				history := model.BestDungeonHistory{
					RoleId:            po.RoleId,
					DungeonId:         dungeon.Dungeon.Id,
					Duration:          dungeon.Duration,
					Level:             dungeon.KeystoneLevel,
					Finished:          dungeon.IsCompletedWithinTime,
					CompleteTimeStamp: dungeon.CompletedTimestamp,
				}
				for i, affix := range dungeon.KeystoneAffixes {
					switch i {
					case 0:
						history.Affix1 = affix.Id
					case 1:
						history.Affix2 = affix.Id
					case 2:
						history.Affix3 = affix.Id
					default:
						s.logger.Warnf("Dungeon %d has more than 3 affixes, ignoring extra affixes", dungeon.Dungeon.Id)
					}
				}

				history.Rating = dungeon.MythicRating.Rating // this dungeons rating
				// Process dungeon members
				{
					members := make([]int, 0, 4)
					for _, member := range dungeon.Members {
						if member.Character.Id != po.RoleId {
							members = append(members, member.Character.Id)
						}
					}

					for i, member := range members {
						switch i {
						case 0:
							history.Member1 = member
						case 1:
							history.Member2 = member
						case 2:
							history.Member3 = member
						case 3:
							history.Member4 = member
						}
					}
				}

				bestDungeons = append(bestDungeons, &history)
				s.stm.SetRoleState(name, realm, enum.StateReady) // mark the player normal
				//s.storage.Set(ctx, "", &history, global.UserCacheTime)

			}
			if len(bestDungeons) != 0 {
				db.
					Clauses(clause.OnConflict{UpdateAll: true}).
					//Select("duration", "level", "complete_time_stamp", "member1", "member2", "member3", "member4", "affix1", "affix2", "affix3", "rating").
					Save(&bestDungeons) // save to database
			}
		}
	}

	if len(bestDungeons) > 0 {
		lastUpdate := bestDungeons[0].Updated
		now := time.Now().UnixMilli()
		if now-lastUpdate > 1000*60*60*8 { // 8 hours
			updateBestDungeon()
		}
	}
	if len(bestDungeons) == 0 {
		s.logger.Info("empty best dungeons from db, try to get from api")
		updateBestDungeon()
	}

	return bestDungeons
}

func (s *Service) PlayerPeriodDungeons(ctx context.Context, name, realm string) (dungeons []*model.DungeonPeriodHistory) {
	po := s.playerPO(ctx, name, realm)
	if po == nil || po.Token == "" {
		return nil
	}
	token := po.Token
	periodDungeons := make([]*model.DungeonPeriodHistory, 0, 10)
	db := s.storage.GetDB().(*gorm.DB)
	db.Where("role_id = ? and period = ?", po.RoleId, s.period.Period()).Find(&periodDungeons)

	if len(periodDungeons) == 0 {
		s.logger.Debug("empty best dungeons from db, try to get from api")
		d, err := s.api.Period(ctx, token)

		if errors.Is(err, cnModule.ErrorRoleNotAllowed) {
			s.logger.Errorf("error getting summary: %v", err)
			s.stm.SetRoleState(name, realm, enum.StateNotAllowed) // mark the player not found
			return
		} else if errors.Is(err, cnModule.ErrorResponseNotFound) {
			s.stm.SetRoleState(name, realm, enum.StateNotExists)
			return
		} else if errors.Is(err, cnModule.ErrorResponseCodeNotZero) {
			s.stm.SetRoleState(name, realm, enum.StateNotAllowed) // mark the player not allowed
			return
		}

		if d == nil || len(d.CurrentPeriod.BestRuns) == 0 {
			s.stm.SetRoleState(name, realm, enum.StateReady) // mark the player normal
			return periodDungeons                            // no dungeons found, just return empty
		}

		for _, dungeon := range d.CurrentPeriod.BestRuns {
			history := model.DungeonPeriodHistory{
				RoleId:            po.RoleId,
				Period:            s.period.Period(), // current period id
				DungeonId:         s.converter.DungeonNameToId(dungeon.Dungeon.Name),
				Duration:          dungeon.Duration,
				Level:             dungeon.KeystoneLevel,
				Finished:          dungeon.IsCompletedWithinTime,
				CompleteTimeStamp: dungeon.CompletedTimestamp,
			}

			history.Rating = dungeon.MythicRating.Rating // this dungeons rating
			// Process dungeon members

			periodDungeons = append(periodDungeons, &history)
			s.stm.SetRoleState(name, realm, enum.StateReady) // mark the player normal
			/*	s.storage.Set(ctx, "", &history, global.UserCacheTime)*/
		}

		if len(periodDungeons) != 0 {
			db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&periodDungeons)
		}
	}

	return periodDungeons
}

func (s *Service) dungeonHistoryToDTO(
	ctx context.Context,
	history *model.BestDungeonHistory,
) (dto *model.BestDungeonHistoryDTO) {
	// convert dungeon id to name
	dto = &model.BestDungeonHistoryDTO{
		Name:              s.converter.DungeonIdToName(history.DungeonId),
		Finished:          history.Finished,
		Duration:          history.Duration,
		Level:             history.Level,
		CompleteTimeStamp: history.CompleteTimeStamp,
		Rating:            int(history.Rating), // this dungeons rating
	}
	dto.Affixes = make([]model.AffixDTO, 0, 3)
	for _, affixId := range []int{history.Affix1, history.Affix2, history.Affix3} {
		if affixId == 0 {
			continue // skip if affix id is 0
		}
		name := s.converter.AffixIdToName(affixId)
		description := s.converter.AffixDescription(affixId)
		asset := s.converter.AffixIdToIcon(affixId)

		dto.Affixes = append(dto.Affixes, model.AffixDTO{
			Name:        name,
			Description: description,
			Asset:       asset,
		})

	}

	return dto
}

func (s *Service) periodDungeonToDTO(
	ctx context.Context,
	history *model.DungeonPeriodHistory,
) (dto *model.BestDungeonHistoryDTO) {
	// convert dungeon id to name
	dto = &model.BestDungeonHistoryDTO{
		Name:              s.converter.DungeonIdToName(history.DungeonId),
		Finished:          history.Finished,
		Duration:          history.Duration,
		Level:             history.Level,
		CompleteTimeStamp: history.CompleteTimeStamp,
		Rating:            int(history.Rating), // this dungeons rating
	}
	/*	dto.Affixes = make([]model.AffixDTO, 0, 3)
		for _, affixId := range []int{history.Affix1, history.Affix2, history.Affix3} {
			if affixId == 0 {
				continue // skip if affix id is 0
			}
			name := s.converter.AffixIdToName(affixId)
			description := s.converter.AffixDescription(affixId)
			asset := s.converter.AffixIdToIcon(affixId)

			dto.Affixes = append(dto.Affixes, model.AffixDTO{
				Name:        name,
				Description: description,
				Asset:       asset,
			})

		}*/

	return dto
}

func (s *Service) onStart(ctx context.Context) error {
	s.storage.Migrate(model.Character{})
	s.storage.Migrate(psm.RoleToken{})
	s.storage.Migrate(model.BestDungeonHistory{})
	s.storage.Migrate(model.DungeonPeriodHistory{})

	// no more need local storage from here
	//s.debugTestUri()
	go func() {
		s.logger.Info("Player service initializing....")
		defer s.logger.Info("Player service initialized")

		s.logger.Info("init role token from database")
		s.initRoleToken(context.Background()) // init role token from database
		s.logger.Info("init role token done")

		s.storeDTO()
	}()

	return nil
}

func (s *Service) onStop(ctx context.Context) error {
	s.logger.Info("Player service stopped")

	return nil
}

func (s *Service) initRoleToken(ctx context.Context) {
	db := s.storage.GetDB().(*gorm.DB)
	result := make([]*psm.RoleToken, 0)
	err := db.
		Model(&model.Character{}).
		Select(" role_id, token").
		Scan(&result).
		Error
	if err != nil {
		s.logger.Errorf("error getting all bnet ids: %v", err)
		return
	}

	go db.CreateInBatches(result, 1000) // store the role token to database

	{ // batch sync to storage
		temp := make([]any, 0, len(result))
		for _, c := range result {
			temp = append(temp, c)
		}
		s.storage.
			BatchSet(
				context.Background(),
				temp,
				global.RoleTokenCacheTime,
			) // store the role token to database
	}
	s.logger.Infof("init role token done, %d records", len(result))
	return
}

/*func (s *Service) loadPlayerSummaryIntoRedisAndMem() {
	s.logger.Info("load player summary into redis and mem")
	db := s.storage.GetDB().(*gorm.DB)
	var cache []*model.Character
	db.Model(&model.Character{}).Where("level = 80 and allow = 1").Find(&cache)
	s.logger.Infof("found %d characters in db to load into redis and mem", len(cache))

	cacheDTO := func(c *model.Character) { //write all mysql's data to redis and mem
		var dtoKey strings.Builder
		dtoKey.WriteString(c.Name)
		dtoKey.WriteString("-")
		dtoKey.WriteString(c.Realm)
		dto := s.buildPlayerDTO(context.Background(), c) // build the dto from character
		if dto == nil {
			s.logger.Warnf("failed to build dto for %s-%s", c.Name, c.Realm)
			return
		}
		buf, err := sonic.Marshal(dto)
		if err != nil {
			s.logger.Warnf("failed to marshal dto for %s-%s: %v", c.Name, c.Realm, err)
			return // skip this dto if marshal failed
		} // marshal the dto to json, this is a must for cache

		if err := s.storage.FlushCache(context.Background(), dtoKey.String(), buf, global.DTOCacheTime); err != nil {
			s.logger.Warnf("failed to store dto for %s-%s: %v", c.Name, c.Realm, err)
		}

	}

	for _, c := range cache {
		cacheDTO(c)
		s.storage.FlushCache(context.Background(), c.Key(), c, global.UserCacheTime) // store the object to cache
	}
	s.logger.Info("load player summary into redis and mem done")
	return
}
*/

/*func (s *Service) stateToString(state int) string {
	switch state {
	case psm.Normal:
		return "normal"
	case psm.NotExists:
		return "not exists"
	case psm.NotAllowed:
		return "not allowed"
	case psm.NeedToUpdate:
		return "need to update"
	case psm.Updating:
		return "updating"
	case psm.NotInDB:
		return "not in db"
	default:
		return "unknown"
	}
}*/

func (s *Service) storeDTO() {
	s.logger.Info("load player summary into mem")
	db := s.storage.GetDB().(*gorm.DB)
	var cache []*model.Character
	db.Model(&model.Character{}).Where("level = 80 and allow = 1").Find(&cache)
	s.logger.Infof("found %d characters in db to load into mem", len(cache))

	cacheDTO := func(c *model.Character) { //write all mysql's data to redis and mem
		var dtoKey strings.Builder
		dtoKey.WriteString(c.Name)
		dtoKey.WriteString("-")
		dtoKey.WriteString(c.Realm)
		dto := s.buildPlayerDTO(context.Background(), c) // build the dto from character
		if dto == nil {
			s.logger.Warnf("failed to build dto for %s-%s", c.Name, c.Realm)
			return
		}
		buf, err := sonic.Marshal(dto)
		if err != nil {
			s.logger.Warnf("failed to marshal dto for %s-%s: %v", c.Name, c.Realm, err)
			return // skip this dto if marshal failed
		} // marshal the dto to json, this is a must for cache

		/*if err := s.storage.FlushCache(context.Background(), dtoKey.String(), buf, global.DTOCacheTime); err != nil {
			s.logger.Warnf("failed to store dto for %s-%s: %v", c.Name, c.Realm, err)
		}
		*/

		compressed, err := helper.Compress(buf) // compress the dto to save memory
		if err != nil {
			s.logger.Errorf("failed to compress dto for %s-%s: %v", c.Name, c.Realm, err)
			return
		}

		s.playerDTOPool.Set(dtoKey.String(), CompressedDTO{
			//rawData:    string(buf),
			compressed: compressed,
			updatedAt:  c.Updated,
		}, 0) // store the dto to cache
		s.stm.SetRoleState(c.Name, c.Realm, enum.StateReady) // set the role state to ready
	}

	var memStatsBefore, memStatsAfter runtime.MemStats
	runtime.ReadMemStats(&memStatsBefore)
	for _, c := range cache {
		cacheDTO(c)
	}
	runtime.ReadMemStats(&memStatsAfter)
	used := memStatsAfter.Alloc - memStatsBefore.Alloc
	s.logger.Infof("player dto key value map cost: %.2f MB\n", float64(used)/1024/1024)
	fmt.Println("player dto key value map cost: ", float64(used)/1024/1024)
	s.logger.Info("load player summary into redis and mem done")

	return
}
