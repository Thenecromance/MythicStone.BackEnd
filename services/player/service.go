package playerservice

import (
	"MythicStone/Interface"
	"MythicStone/enum/contextTag"
	"MythicStone/global"
	"MythicStone/models/game_models"
	"MythicStone/models/model"
	"MythicStone/modules/cache/compressor"
	mem_cache "MythicStone/modules/cache/local"
	redis_cache "MythicStone/modules/cache/redis"
	"MythicStone/modules/database"
	"MythicStone/modules/system/Events"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	psm "MythicStone/services/player/model"
	"context"
	"fmt"
	"github.com/bytedance/sonic"
	"gorm.io/gorm/clause"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	logger    Interface.Logger
	api       *cnModule.Module
	converter *converterservice.Service
	//storage   storage.Storage
	event  *Events.Module
	period *periodservice.Service

	mem      *mem_cache.MemoryCache
	redis    *redis_cache.RedisCache
	db       database.Persistence
	encoding compressor.Compressor

	batches chan *model.Character
	running atomic.Bool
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
	if po.BNetId == 0 || po.Rating == 0 {
		s.logger.Warnf("bnet id or rating is empty for %s-%s", po.Name, po.Realm)
		return
	}
	topRating := &psm.TopRating{
		BNetID: po.BNetId,
	}
	//s.storage.Get(ctx, topRating.Key(), topRating) // get the top rating from storage
	//s.getDataByKey(topRating.Key(), topRating) // get the top rating from storage
	s.getFromRedis(topRating.Key(), topRating) // get the top rating from redis

	if topRating.MaxRating < po.Rating { // if the top rating is lower than the current role's rating, we need to update it
		topRating.MaxRating = po.Rating                                     // update the top rating
		s.setToRedis(topRating.Key(), topRating, global.TopRatingCacheTime) // store the top rating to redis
	}
}
func (s *Service) updateRoleToken(ctx context.Context, po *model.Character) {
	// update the role token in storage
	if po.RoleId == 0 || po.Token == "" {
		s.logger.Warnf("role id or token is empty for %s-%s", po.Name, po.Realm)
		return
	}
	roleToken := &psm.RoleToken{
		Name:   po.Name,
		Realm:  po.Realm,
		RoleID: po.RoleId,
	}
	//s.storage.Get(ctx, roleToken.Key(), roleToken) // get the role token from storage
	s.getFromRedis(roleToken.Key(), roleToken) // get the role token from redis

	if roleToken.Token == "" { // if the role token is not found, we need to update it
		roleToken.Token = po.Token                                          // update the role token
		s.setToRedis(roleToken.Key(), roleToken, global.RoleTokenCacheTime) // store the role token to redis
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
	{
		po = func(name, realm string) (target *model.Character) {
			target = &model.Character{}
			target.Name = name
			target.Realm = s.converter.ServerNameToSlug(realm)
			// exists, err := s.storage.Exists(ctx, target) // try to load from redis first then sql
			//err := s.storage.Get(ctx, target.Key(), target)
			err := s.getDataByKey(target.Key(), target) // try to load from redis first then sql
			/*	db := s.storage.GetDB().(*gorm.DB)
				db.Model(target).Where("name = ? AND realm = ?", name, slug).First(target)*/

			// hope this block code will never be triggered
			if err != nil {
				s.logger.Errorf("error checking existence: %v", err)
				return nil
			}

			// another check to avoid wrong data
			if target.BNetId == 0 && target.RoleId == 0 {
				return nil
			}

			return
		}(name, realm)
	}

	if po == nil { // player's data not found in local
		s.logger.Debugf("%s-%s not found in local, try to request from remote", name, realm)

		po = s.requestPlayerSummary(ctx, name, realm) // reqeust with bid and role  id
		if po == nil {                                // player not found
			s.logger.Debugf("%s-%s not found", name, realm)
			return nil // just return
		}

		// request failed, don't need to be stored
		if po.BNetId == 0 || po.LastLoginTimestamp == 0 {
			s.logger.Infof("%s-%s invalid", name, realm)
			return nil // wrong data, don't need to be stored
		}
		// store the object to local storage
		go func() {
			/*if err := s.storage.Set(ctx, po.Key(), po, global.UserCacheTime); err != nil {
				s.logger.Errorf("error storing object: %v", err)
			}*/
			if err := s.setDataByKey(po.Key(), po, global.TopRatingCacheTime); err != nil {
				s.logger.Errorf("error storing object: %v", err)
				return
			}

			s.updateTopRating(ctx, po) // update the top rating if the player is new or has a new role
			s.updateRoleToken(ctx, po) // update the role token if the player is new or has a new role

		}()

	} else if s.summaryNeedToUpdate(po) { // data need to be updated
		if po.Allow == false { // if the player is not allowed, we don't need to update it
			s.setToRedis(po.Key(), po, global.TopRatingCacheTime) // store the player to memory cache
			return
		}
		//todo: maybe flush the cache can be move to other place
		_ = s.deleteDataByKey(po.Key())

		s.logger.Debugf("%s-%s found in local storage, but need to update", po.Name, po.Realm)
		// data exists in local storage, check role need to update or not
		s.requestPlayerSummaryWithoutBId(ctx, po) // update without bnet id

		// update the new data to local storage
		go func() {
			//if err := s.storage.Set(ctx, po.Key(), po, global.UserCacheTime); err != nil {
			//	s.logger.Errorf("error storing object: %v", err)
			//}

			if err := s.setDataByKey(po.Key(), po, global.TopRatingCacheTime); err != nil {
				s.logger.Errorf("error storing object: %v", err)
				return
			}

			s.updateTopRating(ctx, po) // update the top rating if the player is new or has a new role
			s.updateRoleToken(ctx, po) // update the role token if the player is new or has a new role
		}()
	} else { // flush data to cache but not update in database
		go func() {
			if err := s.setDataByKey(po.Key(), po, global.TopRatingCacheTime); err != nil {
				s.logger.Errorf("error storing object: %v", err)
				return
			}
		}()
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

	target := psm.TopRating{
		BNetID: po.BNetId, // search required
	}
	//s.storage.Get(ctx, target.Key(), &target) // get the top rating from storage
	s.getFromRedis(target.Key(), &target) // get the top rating from redis

	//dto.TopRating = target.MaxRating // set the top rating
	if dto.Rating > target.MaxRating { // if the current role's rating is higher than the top rati
		target.MaxRating = dto.Rating // ng, update it
		//s.storage.Set(ctx, target.Key(), &target, global.TopRatingCacheTime) // update the top rating
		s.setToRedis(target.Key(), &target, global.TopRatingCacheTime) // update the top rating in redis
	} else {
		dto.TopRating = target.MaxRating // set the top rating
	}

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
		ctx = context.WithValue(ctx, contextTag.PlayerSearchError, contextTag.PlayerErrorNotFound)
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

	db := s.db.GetDB()
	db.Where("role_id = ? ", po.RoleId).Find(&bestDungeons)

	updateBestDungeon := func() {
		d, _ := s.api.KeyStone(ctx, token)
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
	db := s.db.GetDB()
	db.Where("role_id = ? and period = ?", po.RoleId, s.period.Period()).Find(&periodDungeons)

	if len(periodDungeons) == 0 {
		s.logger.Debug("empty best dungeons from db, try to get from api")
		d, _ := s.api.Period(ctx, token)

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
	s.running.Store(true) // mark the service as running

	s.db.GetDB().AutoMigrate(model.Character{},
		psm.TopRating{},
		psm.RoleToken{},
		model.BestDungeonHistory{},
		model.DungeonPeriodHistory{})

	go s.batchWritePlayerPO()
	// no more need local storage from here
	//s.debugTestUri()
	go func() {
		s.logger.Info("Player service initializing....")
		defer s.logger.Info("Player service initialized")
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			s.logger.Info("init role token from database")
			s.initRoleToken(context.Background()) // init role token from database
			s.logger.Info("init role token done")
		}()
		go func() {
			defer wg.Done()
			s.logger.Info("init top rating from database")
			s.initTopRating(context.Background()) // init role token from database
			s.logger.Info("init top rating done")
		}()
		wg.Wait()
		s.logger.Info("start to load player summary into redis and mem")
		s.loadPlayerSummaryIntoRedisAndMem() // load player summary into redis and mem
		s.logger.Info("load player summary into redis and mem done")
	}()

	return nil
}

func (s *Service) debugTestUri() {
	type Data struct {
		Name  string `gorm:"column:name"`
		Realm string `gorm:"column:realm"`
	}
	dataList := make([]Data, 0, 1000)
	s.db.GetDB().Model(model.Character{}).Select("name, realm").Limit(1000).Find(&dataList)
	s.logger.Infof("migrated %d characters", len(dataList))

	var list string
	for _, data := range dataList {

		uri := fmt.Sprintf("\"/%s/%s\",", url.QueryEscape(s.converter.ServerSlugToName(data.Realm)), url.QueryEscape(data.Name))

		list += uri + "\n"
		//s.logger.Infof("\"/%s/%s\",", )
	}
	os.WriteFile("data.txt", []byte(list), os.ModeAppend) // append to file
}

func (s *Service) onStop(ctx context.Context) error {
	s.logger.Info("Player service stopped")
	s.running.Store(false) // mark the service as stopped
	return nil
}
func (s *Service) initRoleToken(ctx context.Context) {
	db := s.db.GetDB()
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

		//temp := make([]any, 0, len(result))
		//for _, c := range result {
		//	temp = append(temp, c)
		//}

		//s.storage.
		//	BatchSet(
		//		context.Background(),
		//		temp,
		//		global.RoleTokenCacheTime,
		//	) // store the role token to database

		items := make(map[string][]byte, len(result)) // prepare a map to store the top ratings
		for _, c := range result {
			buf, err := s.encoding.Marshal(c)
			if err != nil {
				continue // skip this item if marshal failed
			}
			items[c.Key()] = buf
			/*if err := s.setToRedis(c.Key(), c, global.TopRatingCacheTime); err != nil {
				s.logger.Errorf("error storing top rating: %v", err)
			}*/
		} //Error 1040: Too many connections
		s.redis.MSet(items, global.RoleTokenCacheTime) // store the top rating to redis

	}
	s.logger.Infof("init role token done, %d records", len(result))
	return
}

func syncNewTopRatings(db *gorm.DB) (int, error) {
	var count int64

	// 使用事务确保操作原子性
	err := db.Transaction(func(tx *gorm.DB) error {
		// 创建临时表存储需要同步的数据
		if err := tx.Exec(`
            CREATE TEMPORARY TABLE temp_new_top_ratings AS
            SELECT b_net_id, MAX(rating) AS max_rating
            FROM characters
            WHERE b_net_id NOT IN (SELECT b_net_id FROM top_ratings)
            GROUP BY b_net_id
        `).Error; err != nil {
			return err
		}
		// 获取临时表中的记录数
		if err := tx.Raw("SELECT COUNT(*) FROM temp_new_top_ratings").Scan(&count).Error; err != nil {
			return err
		}
		// 如果有新记录，插入到目标表
		if count > 0 {
			if err := tx.Exec(`
                INSERT INTO top_ratings (b_net_id, rating, created_at, updated_at)
                SELECT b_net_id, max_rating, NOW(), NOW()
                FROM temp_new_top_ratings
            `).Error; err != nil {
				return err
			}
		}
		// 删除临时表
		return tx.Exec("DROP TEMPORARY TABLE IF EXISTS temp_new_top_ratings").Error
	})
	if err != nil {
		return 0, fmt.Errorf("同步失败: %v", err)
	}
	return int(count), nil
}

func (s *Service) initTopRating(ctx context.Context) {

	result := make([]*psm.TopRating, 0)
	db := s.db.GetDB()
	var count int64
	db.Model(psm.TopRating{}).Count(&count)
	var bnetCount int64
	db.Model(&model.Character{}).Distinct("b_net_id").Count(&bnetCount) // count the bnet id
	if count == 0 || count != bnetCount {
		cnt, _ := syncNewTopRatings(db)
		s.logger.Infof("sync %d new top ratings from characters to top_ratings", cnt)
	}
	s.logger.Infof("init top rating from database, %d records in top_ratings", count)
	db.Model(psm.TopRating{}).Find(&result) // get all top ratings from database
	s.logger.Debugf("found %d top ratings in database", len(result))

	items := make(map[string][]byte, len(result)) // prepare a map to store the top ratings
	for _, c := range result {
		buf, err := s.encoding.Marshal(c)
		if err != nil {
			continue // skip this item if marshal failed
		}
		items[c.Key()] = buf
		/*if err := s.setToRedis(c.Key(), c, global.TopRatingCacheTime); err != nil {
			s.logger.Errorf("error storing top rating: %v", err)
		}*/
	} //Error 1040: Too many connections
	s.redis.MSet(items, global.TopRatingCacheTime) // store the top rating to redis
	return
	//err := db.
	//	Model(&model.Character{}).
	//	Select("b_net_id ,MAX(rating) AS max_rating").
	//	Group("b_net_id").
	//	Scan(&result).
	//	Error
	//if err != nil {
	//	s.logger.Errorf("error getting all bnet ids: %v", err)
	//	return
	//}
	//
	//go db.CreateInBatches(result, 1000) // store the top rating to database
	//
	//{ // batch sync to storage
	//	//temp := make([]any, 0, len(result))
	//	//for _, c := range result {
	//	//	temp = append(temp, c)
	//	//}
	//	//s.storage.
	//	//	BatchSet(
	//	//		context.Background(),
	//	//		temp,
	//	//		global.TopRatingCacheTime,
	//	//	) // store the top rating to database
	//
	//	for _, c := range result {
	//		if err = s.storage.FlushCache(ctx, c.Key(), c, global.TopRatingCacheTime); err != nil {
	//			s.logger.Errorf("error storing top rating: %v", err)
	//		}
	//	}
	//}
	//s.logger.Infof("init top rating done, %d records", len(result))
	///*db.CreateInBatches(result, 1000)
	//s.logger.Infof("init top rating done, %d records", len(result))*/
	//return
}

func (s *Service) loadPlayerSummaryIntoRedisAndMem() {
	s.logger.Info("load player summary into redis and mem")
	db := s.db.GetDB()
	var cache []*model.Character
	db.Model(&model.Character{}).Where("level = 80 and allow = 1").Find(&cache)
	s.logger.Infof("found %d characters in db to load into redis and mem", len(cache))

	cacheDTO := func(c *model.Character) { //write all mysql's data to redis and mem
		var dtoKey strings.Builder
		dtoKey.WriteString("dto:")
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

		if err := s.setToMemory(dtoKey.String(), buf, global.DTOCacheTime); err != nil {
			s.logger.Warnf("failed to store dto for %s-%s: %v", c.Name, c.Realm, err)
		}
	}

	s.logger.Info("start to cache")
	for _, c := range cache {
		cacheDTO(c)
		//s.setToRedis(c.Key(), c, global.UserCacheTime) // store the object to cache
	}
	items := make(map[string][]byte, len(cache)) // prepare a map to store the characters
	for _, c := range cache {
		buf, err := s.encoding.Marshal(c)
		if err != nil {
			s.logger.Warnf("failed to marshal character %s-%s: %v", c.Name, c.Realm, err)
			continue // skip this item if marshal failed
		}
		items[c.Key()] = buf

	}
	s.redis.MSet(items, global.UserCacheTime)

	s.logger.Info("load player summary into redis and mem done")
	return
}
