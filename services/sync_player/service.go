// Path: sync_player
package sync_playerservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"MythicStone/models/model"
	"MythicStone/modules/system/Events"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	playerservice "MythicStone/services/player"
	"context"
	"gorm.io/gorm"
	"strings"
	"sync"
)

// Service represents the sync player service.
type Service struct {
	api       *cnModule.Module
	player    *playerservice.Service
	converter *converterservice.Service
	period    *periodservice.Service
	logger    Interface.Logger
	db        *gorm.DB
	event     *Events.Module

	infectionMode bool
	queue         chan model.PrepareToSync

	bestDungeonsLock sync.Mutex // lock for bestDungeons and periodDungeons
	bestDungeons     []*model.BestDungeonHistory

	periodDungeonsLock sync.Mutex // lock for periodDungeons
	periodDungeons     []*model.DungeonPeriodHistory

	playersLock sync.Mutex // lock for players
	players     []*model.Character
	idx         int

	running bool
}

// New creates and returns a new Service instance for syncing players.
func New(
	cn *cnModule.Module,
	player *playerservice.Service,
	period *periodservice.Service,
	converter *converterservice.Service,
	logger Interface.Logger,
	db *gorm.DB,
	event *Events.Module) *Service {
	logger.Debug("New sync_player_service.Service called")
	return &Service{
		api:           cn,
		player:        player,
		period:        period,
		converter:     converter,
		logger:        logger,
		db:            db,
		event:         event,
		infectionMode: true, // disable infection mode by default
		queue:         make(chan model.PrepareToSync, 1024),

		running: true,
	}
}

// onStart initializes the sync player service and starts background goroutines.
func (s *Service) onStart(ctx context.Context) error {
	s.logger.Debug("onStart called")
	s.db.AutoMigrate(&model.PrepareToSync{})
	if s.bestDungeons == nil {
		s.bestDungeons = make([]*model.BestDungeonHistory, 0, 1000)
	}
	if s.periodDungeons == nil {
		s.periodDungeons = make([]*model.DungeonPeriodHistory, 0, 1000)
	}
	if s.players == nil {
		s.players = make([]*model.Character, 0, 1000)
	}

	//go s.updatePlayers() // if uncomment this, system will sync all players in the pending db
	return nil
}

// onStop is called to running the sync player service (currently a no-op).
func (s *Service) onStop(ctx context.Context) error {
	s.logger.Debug("onStop called")
	s.running = false
	return nil
}

// receiveMessage listens for player sync events from the event bus and processes them.
func (s *Service) receiveMessage(ctx context.Context) {
	s.logger.Debug("receiveMessage called")
	s.logger.Info("sync player service started")
	msgs, err := s.event.Subscribe(ctx, global.PlayerSearchByNameEvent)
	if err != nil {
		s.logger.Errorf("subscribe sync.player error: %v", err)
		return
	}
	for msg := range msgs {
		s.logger.Debugf("sync.player UUID: %s , Payload:%s", msg.UUID, msg.Payload)

		//split the payload as name and realm

		data := strings.Split(string(msg.Payload), "@")
		if len(data) != 2 {
			s.logger.Errorf("sync.player payload error: %s", msg.Payload)
			msg.Ack()
			continue
		}

		p := model.PrepareToSync{
			Name:   data[0],
			Server: data[1],
		}

		if s.infectionMode {
			s.queue <- p
		} else {
			p.Store(ctx, s.db)
		}

		msg.Ack()
	}

	s.logger.Info("sync player service stopped")
}

//// prepareUpdateService initializes the service for updating players by cleaning up the pending database
//// and preparing the in-memory data structures for tracking player data during the sync process.
//func (s *Service) prepareUpdateService() {
//	s.db.Delete(&model.PrepareToSync{}, "name != null") // clean up the pending db
//	s.syncPlayerDbToPending()                           // sync players from db to pending queue
//	if s.bestDungeons == nil {
//		s.bestDungeons = make([]*model.BestDungeonHistory, 0, 1000)
//	}
//	if s.periodDungeons == nil {
//		s.periodDungeons = make([]*model.DungeonPeriodHistory, 0, 1000)
//	}
//	if s.players == nil {
//		s.players = make([]*model.Character, 0, 1000)
//	}
//}
//
//// updatePlayers consumes the queue and attempts to sync each player, logging the result.
//func (s *Service) updatePlayers() {
//	s.logger.Debug("updatePlayers called")
//	s.prepareUpdateService() // prepare the service for update
//	start := time.Now()
//
//	// according to the game design, we can easily know that all players contain a graph for each others,
//	//(each player at lease has 0 edge to other players, max is 32 edges)
//	//just use BFS to iterate all players in the pending db
//	// 0 means this player is not allowed to show.
//	for s.running {
//		// request all players from pending db
//		pending := s.getPlayerFromPendingDb()
//		s.idx += 1
//		if pending == nil {
//			s.logger.Info("all players has been synced, waiting for new players cost : ", time.Since(start))
//			s.logger.Info("synced player count: ", len(s.players))
//			s.idx = 0 // reset index for next sync
//			return
//		}
//		s.logger.Infof("start sync round %d , with %d players", s.idx, len(pending))
//
//		//split 100 as 1 group
//		for i := 0; i < len(pending); i += 100 {
//			end := i + 100
//			if end > len(pending) {
//				end = len(pending)
//			}
//			group := pending[i:end]
//			//use goroutine to sync players in group
//			var wg sync.WaitGroup
//			wg.Add(len(group))
//			for _, p := range group {
//				go func(p *model.PrepareToSync) {
//					defer wg.Done()
//					s.syncPlayer(p)
//				}(p)
//			}
//			wg.Wait() // wait for all goroutines to finish
//		}
//
//	}
//}
//
//// syncPlayer processes a single player record by retrieving and updating their character information,
//// best dungeon runs, and period dungeon data from the API. The updated data is stored in memory buffers
//// for batch writing to the database later.
//func (s *Service) syncPlayer(p *model.PrepareToSync) {
//	var wg sync.WaitGroup
//
//	var character model.Character
//	summary := s.updatePlayerInfo(p.Name, p.Server)
//	if summary == nil {
//		return
//	}
//
//	if p.RoleId == 0 || p.BnetId == 0 { // means this is a new player
//		cc, err := s.api.SummaryFromCC(context.Background(), summary.CharacterSummary.Name, summary.CharacterSummary.Realm.Name)
//		if err != nil {
//			s.logger.Errorf("syncPlayerInfo error: %v", err)
//			return
//		}
//		character.BNetId = cc.BnetId
//		character.RoleId, _ = strconv.Atoi(cc.RoleId)
//		s.logger.Infof("syncPlayerInfo: %s %s, BNetId: %d, RoleId: %d", summary.CharacterSummary.Name, summary.CharacterSummary.Realm.Name, character.BNetId, character.RoleId)
//	} else {
//		character.BNetId = p.BnetId
//		character.RoleId = p.RoleId
//	}
//
//	character.Name = summary.CharacterSummary.Name
//	character.Realm = summary.CharacterSummary.Realm.Slug
//	character.Level = summary.CharacterSummary.Level
//	character.LastLoginTimestamp = summary.CharacterSummary.LastLoginTimestamp
//	character.AverageItemLevel = summary.CharacterSummary.AverageItemLevel
//	character.EquippedItemLevel = summary.CharacterSummary.EquippedItemLevel
//	character.Allow = summary.Allow
//	character.Class = summary.CharacterSummary.CharacterClass.Id
//	character.Spec = s.converter.SpecNameToId(summary.CharacterSummary.ActiveSpec.Name)
//	character.Race = s.converter.RaceNameToId(summary.CharacterSummary.Race.Name)
//	character.Token = summary.Token
//	character.Rating = 0
//	token := summary.Token
//
//	if character.Allow {
//		wg.Add(2)
//		{
//
//			go func() {
//				defer wg.Done()
//				dungeons := s.updatePlayerBestDungeons(token)
//				if dungeons == nil {
//					return
//				}
//
//				character.Rating = float32(dungeons.MythicRating.Rating)
//				for _, dungeon := range dungeons.BestRuns {
//					history := model.BestDungeonHistory{
//						RoleId:            character.RoleId,
//						DungeonId:         dungeon.Dungeon.Id,
//						Duration:          dungeon.Duration,
//						Level:             dungeon.KeystoneLevel,
//						Finished:          dungeon.IsCompletedWithinTime,
//						CompleteTimeStamp: dungeon.CompletedTimestamp,
//					}
//					for i, affix := range dungeon.KeystoneAffixes {
//						switch i {
//						case 0:
//							history.Affix1 = affix.Id
//						case 1:
//							history.Affix2 = affix.Id
//						case 2:
//							history.Affix3 = affix.Id
//						default:
//							s.logger.Warnf("Dungeon %d has more than 3 affixes, ignoring extra affixes", dungeon.Dungeon.Id)
//						}
//					}
//
//					history.Rating = dungeon.MythicRating.Rating // this dungeons rating
//					// Process dungeon members
//					{
//						members := make([]int, 0, 4)
//						for _, member := range dungeon.Members {
//							if member.Character.Id != character.RoleId {
//								members = append(members, member.Character.Id)
//							}
//						}
//
//						for i, member := range members {
//							switch i {
//							case 0:
//								history.Member1 = member
//							case 1:
//								history.Member2 = member
//							case 2:
//								history.Member3 = member
//							case 3:
//								history.Member4 = member
//							}
//						}
//					}
//
//					s.bestDungeonsLock.Lock()
//					s.bestDungeons = append(s.bestDungeons, &history)
//					s.bestDungeonsLock.Unlock()
//				}
//
//				/*		for _, dungeon := range dungeons.BestRuns {
//						history := model.BestDungeonHistory{
//							RoleId:            character.RoleId,
//							DungeonId:         dungeon.Dungeon.Id,
//							Duration:          dungeon.Duration,
//							Level:             dungeon.KeystoneLevel,
//							Finished:          dungeon.IsCompletedWithinTime,
//							CompleteTimeStamp: dungeon.CompletedTimestamp,
//						}
//						members := make([]int, 0, 4)
//						for _, member := range dungeon.Members {
//							if member.Character.Id != character.RoleId {
//								members = append(members, member.Character.Id)
//
//								go s.db.Clauses(clause.OnConflict{
//									UpdateAll: false, // when triggered conflict, do not update
//								}).Save(&model.PrepareToSync{
//									RoleId:    member.Character.Id,
//									Name:      member.Character.Name,
//									Server:    member.Character.Realm.Slug,
//									JobsIndex: s.idx,
//								})
//							}
//						}
//
//						for i, member := range members {
//							switch i {
//							case 0:
//								history.Member1 = member
//							case 1:
//								history.Member2 = member
//							case 2:
//								history.Member3 = member
//							case 3:
//								history.Member4 = member
//							}
//						}
//
//						s.bestDungeonsLock.Lock()
//						s.bestDungeons = append(s.bestDungeons, &history)
//						s.bestDungeonsLock.Unlock()
//					}*/
//			}()
//		}
//
//		// current period dungeon runs
//		{ // temp disable period dungeon runs
//			go func() {
//				wg.Done()
//				period := s.updatePlayerPeriodDungeons(token)
//				if period == nil {
//					return
//				}
//				for _, dungeon := range period.CurrentPeriod.BestRuns {
//					history := model.DungeonPeriodHistory{
//						RoleId:            character.RoleId,
//						Period:            s.period.Period() - 1, // temp to -1 , just because the blizzard api provide the current period, not the cn last period
//						DungeonId:         s.converter.DungeonNameToId(dungeon.Dungeon.Name),
//						Duration:          dungeon.Duration,
//						Level:             dungeon.KeystoneLevel,
//						Finished:          dungeon.IsCompletedWithinTime,
//						CompleteTimeStamp: dungeon.CompletedTimestamp,
//					}
//
//					s.periodDungeonsLock.Lock()
//					s.periodDungeons = append(s.periodDungeons, &history)
//					s.periodDungeonsLock.Unlock()
//				}
//
//			}()
//		}
//
//	}
//
//	wg.Wait()
//	s.playersLock.Lock()
//	s.players = append(s.players, &character)
//	s.playersLock.Unlock()
//}
//
//// syncPlayerDbToPending retrieves eligible characters from the database and adds them to the pending sync queue.
//// It only selects characters that are allowed, at max level, without BNet IDs, and have active names.
//func (s *Service) syncPlayerDbToPending() {
//
//	characterList := make([]*model.Character, 0)
//	border := time.Now().Add(-time.Hour * 24 * 14) // 14 days ago
//	stamp := border.UnixMilli()
//	s.logger.Debugf("syncPlayerDbToPending called, last login timestamp > %d", stamp)
//	// only need to sync players that are allowed, at max level, and have a valid name
//	//( this bug is caused by mysql, due to some name has invalid characters, it will be stored as '***' in the db)
//
//	err := s.db.Model(&model.Character{}).Where("allow = 1 and level = 80 and name != '***'").Find(&characterList).Error
//	if err != nil {
//		s.logger.Errorf("syncPlayerDbToPending error: %v", err)
//	}
//	s.logger.Infof("syncing %d players from db", len(characterList))
//	pending := make([]model.PrepareToSync, 0, len(characterList))
//	for _, p := range characterList {
//		pending = append(pending, model.PrepareToSync{
//			RoleId:    p.RoleId,
//			BnetId:    p.BNetId,
//			Name:      p.Name,
//			Server:    p.Realm,
//			JobsIndex: s.idx,
//		})
//	}
//
//	s.db.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(&pending, 1000)
//	//s.db.Commit()
//	s.logger.Infof("syncing %d players from db done", len(characterList))
//
//}
//
//// getPlayerFromPendingDb retrieves the batch of players from the pending database that match the current job index.
//// Returns nil if no players are found for the current batch.
//func (s *Service) getPlayerFromPendingDb() []*model.PrepareToSync {
//	s.logger.Debug("getPlayerFromPendingDb called")
//	var pending []*model.PrepareToSync
//	s.db.Where("jobs_index = ?", s.idx).Find(&pending)
//	if len(pending) == 0 {
//		s.logger.Warn("no pending players found in db")
//		return nil
//	}
//	s.logger.Infof("found %d pending players in db", len(pending))
//	return pending
//
//}
//
//// updatePlayerInfo retrieves a player's character summary information from the API.
//// Returns nil if the player data cannot be retrieved or is invalid.
//func (s *Service) updatePlayerInfo(name, realm string) *game_models.Summary {
//	s.logger.Debugf("updatePlayerInfo called for %s %s", name, realm)
//
//	summary, err := s.api.CharacterSummary(context.Background(), name, realm)
//	if err != nil {
//		s.logger.Warnf("updatePlayerInfo [%s-%s] error: %v", name, realm, err)
//		return nil
//	}
//	if summary == nil {
//		s.logger.Warnf("updatePlayerInfo [%s-%s] summary is nil", name, realm)
//		return nil
//	}
//
//	return summary
//}
//
//// updatePlayerBestDungeons retrieves a player's best dungeon runs for the current season using their auth token.
//// Returns nil if the data cannot be retrieved.
//func (s *Service) updatePlayerBestDungeons(token string) *game_models.DungeonSeason {
//	dungeons, err := s.api.KeyStone(context.Background(), token)
//	if err != nil {
//		s.logger.Errorf("updatePlayerRating error: %v", err)
//		return nil
//	}
//	s.logger.Debugf("updatePlayerRating called for token %s, dungeons: %v", token, dungeons)
//	return dungeons
//
//}
//
//// updatePlayerPeriodDungeons retrieves a player's dungeon runs for the current period using their auth token.
//// Returns nil if the data cannot be retrieved.
//func (s *Service) updatePlayerPeriodDungeons(token string) *game_models.PeriodDungeon {
//	period, err := s.api.Period(context.Background(), token)
//	if err != nil {
//		s.logger.Errorf("updatePlayerPeriodDungeons error: %v", err)
//		return nil
//	}
//	return period
//}
//
//// BatchedWriter runs in a separate goroutine to periodically flush accumulated player data
//// to the database in batches, reducing database load and improving performance.
//func (s *Service) BatchedWriter() {
//	for s.running {
//		if len(s.bestDungeons) > 0 {
//			s.bestDungeonsLock.Lock()
//			s.logger.Debugf("BatchedWriter: writing %d best dungeons to db", len(s.bestDungeons))
//			s.db.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(s.bestDungeons, 1000)
//			s.bestDungeons = make([]*model.BestDungeonHistory, 0, 1000)
//			s.bestDungeonsLock.Unlock()
//
//		}
//		if len(s.periodDungeons) > 0 {
//			s.periodDungeonsLock.Lock()
//			s.logger.Debugf("BatchedWriter: writing %d period dungeons to db", len(s.periodDungeons))
//			s.db.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(s.periodDungeons, 1000)
//
//			s.periodDungeons = make([]*model.DungeonPeriodHistory, 0, 1000)
//			s.periodDungeonsLock.Unlock()
//		}
//		if len(s.players) > 0 {
//			s.playersLock.Lock()
//			s.logger.Debugf("BatchedWriter: writing %d players to db", len(s.players))
//			s.db.Clauses(clause.OnConflict{UpdateAll: true}).
//				CreateInBatches(s.players, 1000)
//			s.players = make([]*model.Character, 0, 1000)
//			s.playersLock.Unlock()
//		}
//
//		time.Sleep(1 * time.Minute) // wait for 5 seconds before next check
//	}
//}
