// Path: sync_player
package sync_playerservice

import (
	"MythicStone/Interface"
	playerservice "MythicStone/services/player"
	"MythicStone/services/player/model"
	"context"
	"gorm.io/gorm"
	"sync"
)

type Service struct {
	player *playerservice.Service
	logger Interface.Logger
	db     *gorm.DB
}

func (s *Service) onStart(ctx context.Context) error {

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

func (s *Service) syncPlayers(ctx context.Context, players []model.Character) {
	var wg sync.WaitGroup
	wg.Add(len(players))
	for _, p := range players {
		go func(pp model.Character) {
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

func (s *Service) SyncAllPlayers(ctx context.Context) {
	var wait_for_sync []model.Character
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
