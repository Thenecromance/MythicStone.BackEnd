// Path: sync_player
package sync_playerservice

import (
	"MythicStone/Interface"
	"MythicStone/modules/system/Events"
	cnModule "MythicStone/modules/thirdparty/cn"
	playerservice "MythicStone/services/player"
	pmodel "MythicStone/services/player/model"
	"MythicStone/services/sync_player/model"
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	api    *cnModule.Module
	player *playerservice.Service
	logger Interface.Logger
	db     *gorm.DB
	event  *Events.Module

	infectionMode bool
	queue         chan model.PendingToSync
}

func New(player *playerservice.Service, logger Interface.Logger, db *gorm.DB, event *Events.Module) *Service {
	return &Service{
		player:        player,
		logger:        logger,
		db:            db,
		event:         event,
		infectionMode: true, // disable infection mode by default
		queue:         make(chan model.PendingToSync, 1024),
	}
}

func (s *Service) onStart(ctx context.Context) error {
	// todo: when going to production, uncomment this line
	//s.db.AutoMigrate(&model.PendingToSync{})

	go s.receiveMessage(context.Background())
	go s.HandlePlayer()
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

// receiveMessage received message from event bus which player service will send new player to sync
func (s *Service) receiveMessage(ctx context.Context) {
	s.logger.Info("sync player service started")
	msgs, err := s.event.Subscribe(ctx, "sync.player")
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

		p := model.PendingToSync{
			Name:   data[0],
			Server: data[1],
			State:  model.UpdateByRequest,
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

/*func (s *Service) syncPlayers(ctx context.Context, players []pmodel.Character) {
	var wg sync.WaitGroup
	wg.Add(len(players))
	for _, p := range players {
		go func(pp pmodel.Character) {
			defer wg.Done()
			s.logger.Infof("syncing player %s %s", pp.Name, pp.Realm)
			_ = s.player.Player(ctx, p.Name, p.Realm)
		}(p)
	}
	wg.Wait()
}

func (s *Service) syncRecordedPlayers(ctx context.Context, players []model.PendingToSync) {
	var wg sync.WaitGroup
	wg.Add(len(players))
	for _, p := range players {
		go func(pp model.PendingToSync) {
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
	var wait_for_sync []model.PendingToSync
	s.db.Where("valid = 0 or synced = 0").Find(&wait_for_sync)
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
	// first sync all players in recorded_player table
	s.syncPendingToPlayersInDB(ctx)

	// then sync all players in character table which have rating 0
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

}*/

// updateDataInDB get all players in character table which have rating between 2000 and 3000
func (s *Service) jobUpdateDataInDB() {
	var wait_for_sync []pmodel.Character
	border := time.Now().Add(-time.Hour * 24 * 7) // 7 days ago
	stamp := border.UnixMilli()
	s.db.Where("(rating > 2000 and rating< 3000 ) and (last_login_timestamp > ? )", stamp).Find(&wait_for_sync)
	s.logger.Infof("syncing %d players", len(wait_for_sync))

	for _, p := range wait_for_sync {
		/*pending[idx] =*/

		s.queue <- model.PendingToSync{
			Name:   p.Name,
			Server: p.Realm,

			State: model.UpdateDBData,
		}
	}

	var pending []model.PendingToSync
	s.db.Find(&pending)
	for _, p := range pending {
		s.queue <- model.PendingToSync{
			Name:   p.Name,
			Server: p.Server,
			State:  model.UpdateByRequest,
		}
	}

	// clean up all pending_to_sync table
	s.db.Where("name !=''").Delete(&model.PendingToSync{})

	return
}

func (s *Service) HandlePlayer() {
	for p := range s.queue {
		/*s.logger.Infof("syncing player %s %s", player.Name, player.Server)
		if dto := s.player.Player(context.Background(), player.Name, player.Server); dto != nil {
			player.Valid = true
		} else {
			player.Valid = false
		}
		player.Synced = true
		s.db.Clauses(clause.OnConflict{
			UpdateAll: true,
		}).Create(&player)*/

		if dto := s.player.Player(context.Background(), p.Name, p.Server); dto != nil {
			s.logger.Debugf("syncing player %s %s", p.Name, p.Server)
		} else {
			s.logger.Debugf("syncing player %s %s failed", p.Name, p.Server)
		}
	}
}
