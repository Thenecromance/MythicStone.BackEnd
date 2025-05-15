// Path: mythic_dungeon
package mythic_dungeonservice

import (
	"MythicStone/Interface"
	blizzardModule "MythicStone/modules/remote/blizzard"
	storageModule "MythicStone/modules/storage"
	"MythicStone/services/mythic_dungeon/model"
	"context"
	"encoding/json"
	"github.com/robfig/cron/v3"
	"sync"
)

type Service struct {
	api     *blizzardModule.Module
	logger  Interface.Logger
	storage *storageModule.Module

	jobIds []cron.EntryID
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New(api *blizzardModule.Module, logger Interface.Logger) *Service {
	return &Service{
		api:    api,
		logger: logger,
		jobIds: make([]cron.EntryID, 0),
	}
}

func (s *Service) scheduledUpdate() {
	ctx := context.Background()
	s.updateDungeonIndex(ctx)
}

func (s *Service) updateDungeonIndex(ctx context.Context) (dungeons []*model.Dungeon) {

	buf := s.api.MythicDungeon.Index(ctx)
	var Data struct {
		Dungeons []*model.Dungeon `json:"dungeons"`
	}
	if err := json.Unmarshal(buf, &Data); err != nil {
		s.logger.Errorf("failed to unmarshal dungeon list: %v", err)
		return nil
	}

	dungeons = Data.Dungeons
	var wg sync.WaitGroup
	wg.Add(len(dungeons))
	for i := 0; i < len(dungeons); i++ {
		go func(i int) {
			defer wg.Done()
			s.updateDungeonDetails(ctx, dungeons[i])
		}(i)
	}

	return dungeons
}

func (s *Service) updateDungeonDetails(ctx context.Context, dungeon *model.Dungeon) {
	buf := s.api.MythicDungeon.Dungeon(ctx, dungeon.Id)
	var Data struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
		Map  struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"map"`
		Dungeon struct {
			Id int `json:"id"`
		} `json:"dungeon"`
		KeystoneUpgrades []struct {
			UpgradeLevel       int `json:"upgrade_level"`
			QualifyingDuration int `json:"qualifying_duration"`
		} `json:"keystone_upgrades"`
		IsTracked bool `json:"is_tracked"`
	}

	if err := json.Unmarshal(buf, &Data); err != nil {
		s.logger.Errorf("failed to unmarshal dungeon details: %v", err)
		return
	}

	defer s.storage.Store(ctx, dungeon)

	dungeon.DungeonId = Data.Dungeon.Id
	dungeon.MapId = Data.Map.Id
	dungeon.IsTracked = Data.IsTracked
	dungeon.Upgrade1 = Data.KeystoneUpgrades[0].QualifyingDuration
	dungeon.Upgrade2 = Data.KeystoneUpgrades[1].QualifyingDuration
	dungeon.Upgrade3 = Data.KeystoneUpgrades[2].QualifyingDuration
}

func (s *Service) updateDungeonAssets(ctx context.Context, dungeon *model.Dungeon) {
	
}

func (s *Service) GetSeasonDungeons() {
	//s.storage.Get(context.Background(), &model.Dungeon{}, nil)
}
