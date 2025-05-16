// Path: mythic_dungeon
package mythic_dungeonservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	blizzardModule "MythicStone/modules/remote/blizzard"
	storageModule "MythicStone/modules/storage"
	"MythicStone/services/mythic_dungeon/model"
	"context"
	"encoding/json"
	"github.com/robfig/cron/v3"
	"sync"
	"time"
)

type Service struct {
	api           *blizzardModule.Module
	logger        Interface.Logger
	storage       *storageModule.Module
	seasonDungeon []*model.Dungeon
	allDungeons   []*model.Dungeon

	strSeasonCache     string
	strAllDungeonCache string

	jobIds []cron.EntryID
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New(api *blizzardModule.Module, logger Interface.Logger, storage *storageModule.Module) *Service {
	storage.Migrate(&model.Dungeon{}) // migrate the dungeon table
	return &Service{
		api:     api,
		logger:  logger,
		storage: storage,
		jobIds:  make([]cron.EntryID, 0), // for release job from scheduler
	}
}

func (s *Service) scheduledUpdate() {
	ctx := context.Background()
	s.updateDungeonIndex(ctx)
}

func (s *Service) syncFromStorage(ctx context.Context) (dungeons []*model.Dungeon) {

	// fine , me met a very dangerous problem , so far I need to load all datas from storage, but my storage system only support
	// load one by one, THAT'S FUCKING STUPID!!!!!!!!!!! WHAT I'M I DOING THIS SYSTEM!!!!!!!FUCK

	// get all dungeons from storage
	if err := s.storage.GetDB().Find(&s.allDungeons).Error; err != nil {
		s.logger.Errorf("failed to get dungeons from storage: %v", err)
		return nil
	}
	if len(dungeons) == 0 {
		s.logger.Warnf("no dungeons found in storage")
		return nil
	}

	// if dungeon last update time has passed the cache time, then update the dungeon
	if dungeons[0].Updated+global.DungeonCacheTimer.Milliseconds() < time.Now().UnixMilli() {
		dungeons = nil
	}

	dungeons = s.allDungeons

	return dungeons
}

func (s *Service) updateDungeonIndex(ctx context.Context) (dungeons []*model.Dungeon) {

	dungeons = s.syncFromStorage(ctx)
	if dungeons != nil {
		s.logger.Infof("dungeons found in storage, no need to update")
		return dungeons
	}

	buf := s.api.Data.MythicKeystoneDungeonsIndex(ctx)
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
			s.updateDungeonDetails(ctx, dungeons[i]) // update each dungeon details

			s.storage.Store(ctx, dungeons[i]) // store each dungeon details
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
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.updateDungeonAssets(ctx, dungeon) // update each dungeon assets
	}()
	go func() {
		defer wg.Done()
		s.updateDungeonDescription(ctx, dungeon) // update each dungeon description
	}()
	wg.Wait()
}

func (s *Service) updateDungeonAssets(ctx context.Context, dungeon *model.Dungeon) {
	buf := s.api.Data.JournalInstanceMedia(ctx, dungeon.DungeonId)
	if buf == nil {
		s.logger.Warnf("failed to unmarshal journal instance media")
		return
	}
	var response struct {
		Assets []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"assets"`
	}

	if err := json.Unmarshal(buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal journal instance media: %v", err)
		return
	}

	if response.Assets == nil {
		s.logger.Warnf("failed to unmarshal journal instance media")
		return
	}

	dungeon.Asset = response.Assets[0].Value
}

func (s *Service) updateDungeonDescription(ctx context.Context, dungeon *model.Dungeon) {
	buf := s.api.Data.JournalInstance(ctx, dungeon.DungeonId)
	if buf == nil {
		s.logger.Warnf("failed to unmarshal journal instance")
		return
	}
	var response struct {
		Area struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"area"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal journal instance: %v", err)
		return
	}

	if response.Description == "" {
		s.logger.Warnf("failed to unmarshal journal instance")
		return
	}
	dungeon.Description = response.Description
	return
}

func (s *Service) GetSeasonDungeons(ctx context.Context) []*model.Dungeon {
	if s.seasonDungeon == nil {
		s.storage.GetDB().Where("is_tracked = true").Find(&s.seasonDungeon)
	}
	return s.seasonDungeon
}

func (s *Service) GetAllMythicDungeon(ctx context.Context) []*model.Dungeon {
	if s.allDungeons == nil {
		s.syncFromStorage(ctx)
	}
	return s.allDungeons
}
