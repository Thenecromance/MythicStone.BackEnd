// Path: sync_player
package sync_playerservice

import (
	"MythicStone/Interface"
	playerservice "MythicStone/services/player"
	pmodel "MythicStone/services/player/model"
	"MythicStone/services/sync_player/model"
	"context"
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

			/*if pp := s.player.Player(ctx, p.Name, p.Realm); pp != nil {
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

}

func (s *Service) SyncAllPlayers(ctx context.Context) {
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

	/*for _, p := range wait_for_sync {

	}*/
}
