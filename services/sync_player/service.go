// Path: sync_player
package sync_playerservice

import (
	"MythicStone/Interface"
	"MythicStone/models/game_models"
	"MythicStone/models/model"
	"MythicStone/modules/system/Events"
	cnModule "MythicStone/modules/thirdparty/cn"
	converterservice "MythicStone/services/converter"
	periodservice "MythicStone/services/period"
	playerservice "MythicStone/services/player"
	"context"
	"fmt"
	"gorm.io/gorm"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Service represents the sync player service.
type Service struct {
	// fx modules support
	api       *cnModule.Module
	player    *playerservice.Service
	converter *converterservice.Service
	period    *periodservice.Service
	logger    Interface.Logger
	db        *gorm.DB
	event     *Events.Module

	// --- data control ---
	running   atomic.Bool // indicates if the service is running
	collector syncMethods
	batches   chan *model.Character // channel for batch processing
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
	s := &Service{
		api:       cn,
		player:    player,
		period:    period,
		converter: converter,
		logger:    logger,
		db:        db,
		event:     event,
		collector: newSyncAlive(db),
		batches:   make(chan *model.Character, 100), // buffered channel for batch processing

	}

	return s
}

// onStart initializes the sync player service and starts background goroutines.
func (s *Service) onStart(ctx context.Context) error {
	s.logger.Debug("onStart called")
	s.db.AutoMigrate(&model.PrepareToSync{})

	s.running.Store(true)
	go s.BatchWriter() // start the batch writer to process characters
	//go s.doUpdate()
	// do not place the heavy logic in the onStart, it will triggerd the Fx panic (exit without error only return 1)
	// just let it run in the background
	return nil
}

// onStop is called to running the sync player service (currently a no-op).
func (s *Service) onStop(ctx context.Context) error {
	s.logger.Debug("onStop called")
	s.running.Store(false)
	return nil
}

func (s *Service) doUpdate() {
	s.logger.Debug("doUpdate called")
	ctx := context.Background() // use background context for the initial update

	//// clean up the db
	//if err := s.db.Exec("DELETE FROM prepare_to_syncs").Error; err != nil {
	//	s.logger.Errorf("Failed to clean up prepare_to_sync table: %v", err)
	//	return err
	//}

	if s.collector == nil {
		s.collector = &syncAlive{db: s.db}
	}

	if err := s.collector.prepare(ctx); err != nil {
		s.logger.Errorf("Failed to prepare sync collector: %v", err)
		return
	}

	list, err := s.collector.getSyncList(ctx)
	if err != nil {
		s.logger.Errorf("Failed to get sync list: %v , sync stopped", err)
		return
	}

	s.logger.Infof("Sync list retrieved with %d items", len(list))
	if err = s.syncFromRemote(ctx, list); err != nil {
		s.logger.Errorf("Failed to sync from remote: %v", err)
		return
	}

	s.logger.Debug("Sync player service prepared successfully")
	return
}

func (s *Service) syncFromRemote(ctx context.Context, list []*model.PrepareToSync) error {
	s.logger.Debug("syncFromRemote called")
	if len(list) == 0 {
		s.logger.Info("No players to sync from remote.")
		return nil
	}

	for _, role := range list {
		// because of the NetEase's api limit policy, 2 requests must be run synchronously, I can't bypass this limit
		s.logger.Debugf("\n\nSyncing character %s on %s with role ID %d", role.Name, role.Server, role.RoleId)
		var wg sync.WaitGroup
		wg.Add(1) // add a wait group to wait for the character summary to be fetched
		go func() {
			defer wg.Done()                                                    // ensure the wait group is done when the goroutine exits
			sum, err, _ := s.api.CharacterSummary(ctx, role.Name, role.Server) // bugged here
			if err != nil {
				s.logger.Errorf("Failed to get character summary for %s on %s: %v", role.Name, role.Server, err)
				return
			}

			character := s.summaryToCharacter(sum, role.RoleId)
			if character == nil {
				s.logger.Warnf("Character summary for %s on %s is nil, skipping", role.Name, role.Server)
				return
			}
			if character.Allow { // need to sync the character's dungeon rating
				s.logger.Debugf("Character %s on %s is allowed, syncing dungeon rating", character.Name, character.Realm)
				dungeon, err := s.api.KeyStone(ctx, character.Token) //using token to get the character's dungeon rating
				if err != nil {
					s.logger.Errorf("Failed to get keystone rating for %s on %s: %v", character.Name, character.Realm, err)
					return
				}
				if dungeon == nil ||
					dungeon.BestRuns == nil ||
					len(dungeon.BestRuns) == 0 { // means this role has no dungeon rating
					s.logger.Warnf("No dungeon rating found for %s on %s, setting rating to 0", character.Name, character.Realm)
					character.Rating = 0
					return
				}
				s.logger.Debugf("Found dungeon rating for %s on %s, rating: %f", character.Name, character.Realm, dungeon.Rating())
				character.Rating = dungeon.Rating() // get the character's dungeon rating
			}

			s.logger.Debugf("character %s %s sending to db batches writer", character.Name, character.Realm)
			s.batches <- character // send the character to the batch channel for processing
		}()
		wg.Wait() // wait for the character summary to be fetched before continuing
	}

	return nil
}

func (s *Service) summaryToCharacter(summary *game_models.Summary, roleId int) *model.Character {
	if summary == nil {
		return nil
	}

	return &model.Character{
		RoleId: roleId, // pkey
		Allow:  summary.Allow,
		Name:   summary.CharacterSummary.Name,
		Realm:  summary.CharacterSummary.Realm.Slug, // only need to store the slug of the realm
		//Level: summary.CharacterSummary.Level, // no more need to store this, just because all of the roles are level 80 which is in the syncList
		LastLoginTimestamp: summary.CharacterSummary.LastLoginTimestamp, // important data, this value will decide whether the role is alive or not
		AverageItemLevel:   summary.CharacterSummary.AverageItemLevel,
		EquippedItemLevel:  summary.CharacterSummary.EquippedItemLevel,
		Class:              summary.CharacterSummary.CharacterClass.Id,
		Spec:               s.converter.SpecNameToId(summary.CharacterSummary.ActiveSpec.Name),
		Race:               s.converter.RaceNameToId(summary.CharacterSummary.Race.Name),
		Token:              summary.Token, // important data
	}
}

func (s *Service) updateDataByRawSQL(characterList []*model.Character) error {
	s.logger.Debugf("updateDataByRawSQL called with %d characters", len(characterList))
	if len(characterList) == 0 {
		return nil // nothing to update
	}
	/*args := make([]any, 0, len(characterList)*12) // 12 is the number of fields in the Character model
	var query strings.Builder
	query.WriteString(`UPDATE characters AS c SET
		                allow = v.allow,
		                name = v.name,
		                realm = v.realm,
		                last_login_timestamp = v.last_login_timestamp,
		                average_item_level = v.average_item_level,
		                equipped_item_level = v.equipped_item_level,
		                token = v.token,
		                class = v.class,
		                spec = v.spec,
		                race = v.race,
		                rating = v.rating
		                FROM (VALUES`)
	for i, c := range characterList {
		args = append(
			args,
			c.RoleId,
			c.Allow,
			c.Name,
			c.Realm,
			c.LastLoginTimestamp,
			c.AverageItemLevel,
			c.EquippedItemLevel,
			c.Token,
			c.Class,
			c.Spec,
			c.Race,
			c.Rating,
		)
		query.WriteString(`(?,?,?,?,?,?,?,?,?,?,?,?)`)
		if i < len(characterList)-1 {
			query.WriteString(",")
		}
	}
	query.WriteString(`)
		                AS
		            v(role_id,
		                allow,
		                name,
		                realm,
		                last_login_timestamp,
		                average_item_level,
		                equipped_item_level,
		                token,
		                class,
		                spec,
		                race,
		                rating)
		                WHERE c.role_id = v.role_id;`)
	s.logger.Info(query.String())
	return s.db.Exec(query.String(), args...).Error*/

	query := `
    INSERT INTO characters (
        role_id,
        allow,
        name,
        realm,
        last_login_timestamp,
        average_item_level,
        equipped_item_level,
        token,
        class,
        spec,
        race,
        rating,
    	updated
    ) VALUES %s
    ON DUPLICATE KEY UPDATE
        allow = VALUES(allow),
        name = VALUES(name),
        realm = VALUES(realm),
        last_login_timestamp = VALUES(last_login_timestamp),
        average_item_level = VALUES(average_item_level),
        equipped_item_level = VALUES(equipped_item_level),
        token = VALUES(token),
        class = VALUES(class),
        spec = VALUES(spec),
        race = VALUES(race),
        rating = VALUES(rating),
        updated = VALUES(updated);
`
	placeholders := make([]string, 0, len(characterList))
	args := make([]any, 0, len(characterList)*12)
	now := time.Now().UnixMilli()
	for _, c := range characterList {
		placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,?)")
		args = append(
			args,
			c.RoleId,
			c.Allow,
			c.Name,
			c.Realm,
			c.LastLoginTimestamp,
			c.AverageItemLevel,
			c.EquippedItemLevel,
			c.Token,
			c.Class,
			c.Spec,
			c.Race,
			c.Rating,
			now, // updated timestamp
		)
	}
	finalQuery := fmt.Sprintf(query, strings.Join(placeholders, ","))

	return s.db.Exec(finalQuery, args...).Error

}

func (s *Service) updateToDB(characterList []*model.Character) error {
	length := len(characterList)
	if length == 0 {
		return nil // nothing to flush
	}
	/*
		s.logger.Debugf("Flushing %d characters to DB", len(characterList))
		// use CreateInBatches to insert the data in batches
		if err := s.db.
			Clauses(gorm.Clauses{clause.OnConflict{
				UpdateAll: true, // update all fields if there is a conflict
			}}).
			CreateInBatches(characterList, 1000).Error; err != nil {
			s.logger.Errorf("Failed to flush characters to DB: %v", err)
			return err
		}

		return nil*/
	if err := s.updateDataByRawSQL(characterList); err != nil {
		s.logger.Errorf("Failed to update characters to DB: %v", err)
		//panic("updateDataByRawSQL failed, please check the database connection and the SQL syntax")
	}

	// todo:implement the batch update logic in different data size using different methods, to speed up the update process
	/*	if length < 500 { // if the data is less than 500 , directly use Update in loop
			for _, character := range characterList {
				if err := s.db.Model(&model.Character{}).
					//Where("role_id = ?", character.RoleId). // don't need this ,role_id is the primary key
					Select("allow", "name", "realm", "last_login_timestamp",
						"average_item_level", "equipped_item_level",
						"token", "class", "spec", "race", "rating").
					Updates(character).Error; err != nil {
					s.logger.Errorf("Failed to update character %s on %s to DB: %v", character.Name, character.Realm, err)
					return err
				}
			}
		} else if length < 1000 {

		} else {

		}*/

	return nil
}

func (s *Service) BatchWriter() {
	// receive the character from the channel and store it to the db

	cache := make([]*model.Character, 0, 100)
	ticker := time.NewTicker(1 * time.Minute) // 每5秒批量写入一次
	defer ticker.Stop()

	s.logger.Debug("BatchWriter started, waiting for characters to process")
	for s.running.Load() {
		select {
		case character := <-s.batches:
			cache = append(cache, character)
			if len(cache) >= cap(cache) { // if the cache is full, write it to the db

				if err := s.updateToDB(cache); err != nil {
					s.logger.Errorf("Failed to update characters to DB: %v", err)
					s.logger.Debugf("start to retry to write %d characters to DB", len(cache))

				} else {
					cache = cache[:0] // clear the cache after writing
				}

			}
		case <-ticker.C:
			if len(cache) > 0 {
				// flush the cache to the db
				s.logger.Debugf("Flushing %d characters to DB from cache", len(cache))
				if err := s.updateToDB(cache); err != nil {
					s.logger.Errorf("Failed to update characters to DB: %v", err)
					s.logger.Debugf("start to retry to write %d characters to DB", len(cache))
				} else {
					cache = cache[:0] // clear the cache after writing
				}

			}
		}
	}
}

func (s *Service) UpdatePlayers(ctx context.Context, list []*model.Character) error {
	s.logger.Debugf("UpdatePlayers called with %d characters", len(list))
	if len(list) == 0 {
		s.logger.Info("No characters to update, skipping")
		return nil // nothing to update
	}
	//// split the list into batches of 100 characters
	//if len(list) > 100 {
	//	s.logger.Debugf("Splitting %d characters into batches of 100", len(list))
	//	for i := 0; i < len(list); i += 100 {
	//		end := i + 100
	//		if end > len(list) {
	//			end = len(list)
	//		}
	//		batch := list[i:end]
	//		s.logger.Debugf("Processing batch from %d to %d", i, end)
	//		if err := s.updateToDB(batch); err != nil {
	//			s.logger.Errorf("Failed to update batch of characters to DB: %v", err)
	//			return err
	//		}
	//	}
	//} else {
	//	s.logger.Debugf("Updating %d characters directly", len(list))
	//	if err := s.updateToDB(list); err != nil {
	//		s.logger.Errorf("Failed to update characters to DB: %v", err)
	//		return err
	//	}
	//}

	if len(list) <= 100 {

	}

	return nil
}
