// Path: sync_player
package sync_playerservice

import (
	"MythicStone/Interface"
	playerservice "MythicStone/services/player"
	pmodel "MythicStone/services/player/model"
	"MythicStone/services/sync_player/model"
	"context"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sync"
)

type Service struct {
	player *playerservice.Service
	logger Interface.Logger
	db     *gorm.DB
}

func (s *Service) onStart(ctx context.Context) error {
	// todo: when going to production, uncomment this line
	//s.db.AutoMigrate(&model.RecordedPlayer{})

	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New(player *playerservice.Service, logger Interface.Logger, db *gorm.DB) *Service {
	return &Service{
		player: player,
		logger: logger,
		db:     db,
	}
}

func (s *Service) syncPlayers(ctx context.Context, players []pmodel.Character) {
	var wg sync.WaitGroup
	wg.Add(len(players))
	for _, p := range players {
		go func(pp pmodel.Character) {
			defer wg.Done()
			s.logger.Infof("syncing player %s %s", pp.Name, pp.Realm)
			_ = s.player.Player(ctx, p.Name, p.Realm)

			/*if pp := s.player.Player(ctx, p.ApiGroupName, p.Realm); pp != nil {
				pp.Valid = true
			} else {
				pp.Valid = false
			}
			pp.Synced = true*/
			/*	s.db.Clauses(clause.OnConflict{
				UpdateAll: true,
			}).Create(&pp)*/
		}(p)
	}
	wg.Wait()
}

func (s *Service) syncRecordedPlayers(ctx context.Context, players []model.RecordedPlayer) {
	var wg sync.WaitGroup
	wg.Add(len(players))
	for _, p := range players {
		go func(pp model.RecordedPlayer) {
			defer wg.Done()
			s.logger.Infof("syncing player %s %s", pp.Name, pp.Server)
			_ = s.player.Player(ctx, p.Name, p.Server)

			if dto := s.player.Player(ctx, p.Name, p.Server); dto != nil {
				pp.Valid = true
			} else {
				pp.Valid = false
			}
			pp.Synced = true
			s.db.Clauses(clause.OnConflict{
				UpdateAll: true,
			}).Create(&pp)
		}(p)
	}
	wg.Wait()
}

// syncZeroRatingPlayersInDB syncs all players in character table which have rating 0
// means something goes wrong to cause the rating 0
func (s *Service) syncZeroRatingPlayersInDB(ctx context.Context) {
	var wait_for_sync []pmodel.Character
	s.db.Where("rating = 0 AND last_login_timestamp > 1741795659000").Find(&wait_for_sync)
	s.logger.Infof("syncing %d players", len(wait_for_sync))
	go func() {
		//split into 100 as a group
		// and sync them in parallel
		for i := 0; i < len(wait_for_sync); i += 100 {
			end := i + 100
			if end > len(wait_for_sync) {
				end = len(wait_for_sync)
			}
			s.logger.Infof("syncing %d players from %d to %d", len(wait_for_sync[i:end]), i, end)
			s.syncPlayers(ctx, wait_for_sync[i:end])
		}
	}()
}

// syncPendingToPlayersInDB syncs all players in recorded_player table which valid = false and synced = false
func (s *Service) syncPendingToPlayersInDB(ctx context.Context) {
	var wait_for_sync []model.RecordedPlayer
	s.db.Where("rating = 0 AND last_login_timestamp > 1741795659000").Find(&wait_for_sync)
	s.logger.Infof("syncing %d players", len(wait_for_sync))
	go func() {
		//split into 100 as a group
		// and sync them in parallel
		for i := 0; i < len(wait_for_sync); i += 100 {
			end := i + 100
			if end > len(wait_for_sync) {
				end = len(wait_for_sync)
			}
			s.logger.Infof("syncing %d players from %d to %d", len(wait_for_sync[i:end]), i, end)
			s.syncRecordedPlayers(ctx, wait_for_sync[i:end])
		}
	}()
}

// influenceSearchSystem this is a danger system(very dangerous)
// it will search all players by name ,and getting their name , realm
// then it will be used to sync their base info and rating
// this should also can base on the dungeon result to sync the player @see: dungeon response with netease api
func (s *Service) influenceSearchSystem(ctx context.Context) {
	s.logger.Warnf("DANGER this system will use a battle net cookie to search all players by name, and this will might let the netease banned your account!!!")
	if viper.GetBool("sync.danger_mode") == false {
		s.logger.Warnf("the last warning, this might get your account banned!!!, if you really want to use this system, please set sync.danger_mode to true")
		return
	}
	//todo: finish this system
	// plan: 1. get all players' name in character table, make it to unique
	//       2. using the powerful api to directly search the player by name, then it will return all of the players' name and realm
	//       3. erase all the roles which are not 80 level, and request the player data
	//       4. sync the player data to the database
	//       5. updating all the players' dungeon data, it will return some player whose not getting caught by the system
	//       6. compare all the players' name and realm with the database, if the player is not in the database, then put it into the pending list
	//       7. sync the player data to the database

}

func (s *Service) SyncAllPlayers(ctx context.Context) int {
	var wait_for_sync []pmodel.Character
	s.db.Where("rating = 0 AND last_login_timestamp > 1741795659000 and equipped_item_level > 650  ORDER BY `equipped_item_level` desc").Find(&wait_for_sync)

	go func() {
		//split into 100 as a group
		// and sync them in parallel
		for i := 0; i < len(wait_for_sync); i += 100 {
			end := i + 100
			if end > len(wait_for_sync) {
				end = len(wait_for_sync)
			}
			s.logger.Infof("syncing %d players from %d to %d", len(wait_for_sync[i:end]), i, end)
			s.syncPlayers(ctx, wait_for_sync[i:end])
		}
	}()
	return len(wait_for_sync)
	/*for _, p := range wait_for_sync {

	}*/
}
