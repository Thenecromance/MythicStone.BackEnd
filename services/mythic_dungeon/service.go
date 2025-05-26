// Path: mythic_dungeon
package mythic_dungeonservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"MythicStone/modules/storage"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	"MythicStone/services/mythic_dungeon/model"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bytedance/sonic"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type Service struct {
	api           *blizzardModule.Module
	logger        Interface.Logger
	storage       storage.Storage
	seasonDungeon []*model.Dungeon
	allDungeons   []*model.Dungeon

	seasonCacheLock     sync.RWMutex
	strSeasonCache      string
	allDungeonCacheLock sync.RWMutex
	strAllDungeonCache  string

	jobIds []cron.EntryID
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New(api *blizzardModule.Module, logger Interface.Logger, storage storage.Storage) *Service {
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

func (s *Service) syncFromStorage(ctx context.Context) (ok bool) {

	// fine , me met a very dangerous problem , so far I need to load all datas from storage, but my storage system only support
	// load one by one, THAT'S FUCKING STUPID!!!!!!!!!!! WHAT I'M I DOING THIS SYSTEM!!!!!!!FUCK

	// get all dungeons from storage
	if err := s.storage.GetDB().(*gorm.DB).Find(&s.allDungeons).Error; err != nil {
		s.logger.Errorf("failed to get dungeons from storage: %v", err)
		return false
	}
	if len(s.allDungeons) == 0 {
		s.logger.Warnf("no dungeons found in storage")
		return false
	}

	// if dungeon last update time has passed the cache time, then update the dungeon
	if s.allDungeons[0].Updated+global.DungeonCacheTime.Milliseconds() < time.Now().UnixMilli() {
		return false
	}

	return true
}

func (s *Service) updateDungeonIndex(ctx context.Context) {

	if s.syncFromStorage(ctx) {
		s.logger.Infof("dungeons found in storage, no need to update")
		return
	}

	buf := s.api.Data.MythicKeystoneDungeonsIndex(ctx)
	var Data struct {
		Dungeons []*model.Dungeon `json:"dungeons"`
	}
	if err := sonic.Unmarshal(buf, &Data); err != nil {
		s.logger.Errorf("failed to unmarshal dungeon list: %v", err)
		return
	}

	dungeons := Data.Dungeons
	var wg sync.WaitGroup
	wg.Add(len(dungeons))
	for i := 0; i < len(dungeons); i++ {
		go func(i int) {
			defer wg.Done()
			s.updateDungeonDetails(ctx, dungeons[i]) // update each dungeon details

			s.storage.Set(ctx, fmt.Sprintf("dungeon:%s", dungeons[i].Name), dungeons[i], global.DungeonCacheTime) // store each dungeon details
		}(i)
	}
	return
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

	if err := sonic.Unmarshal(buf, &Data); err != nil {
		s.logger.Errorf("failed to unmarshal dungeon details: %v", err)
		return
	}

	defer s.storage.Set(ctx, fmt.Sprintf("dungeon:%s", dungeon.Name), dungeon, global.DungeonCacheTime)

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

	if err := sonic.Unmarshal(buf, &response); err != nil {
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
	if err := sonic.Unmarshal(buf, &response); err != nil {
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

func (s *Service) SeasonDungeons(ctx context.Context) []*model.Dungeon {
	if s.seasonDungeon == nil {
		s.storage.GetDB().(*gorm.DB).Where("is_tracked = true").Find(&s.seasonDungeon)
	}
	return s.seasonDungeon
}

func (s *Service) AllMythicDungeon(ctx context.Context) []*model.Dungeon {
	if s.allDungeons == nil {
		s.syncFromStorage(ctx)
	}
	return s.allDungeons
}
