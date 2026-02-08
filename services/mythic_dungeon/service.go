// Path: mythic_dungeon
package mythic_dungeonservice

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"MythicStone/models/model"
	"MythicStone/modules/storage"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	playerservice "MythicStone/services/player"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bytedance/sonic"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type Service struct {
	api    *blizzardModule.Module
	player *playerservice.Service

	logger        Interface.Logger
	storage       storage.Storage
	seasonDungeon []*model.DungeonData
	allDungeons   []*model.DungeonData

	seasonCacheLock     sync.RWMutex
	strSeasonCache      string
	allDungeonCacheLock sync.RWMutex
	strAllDungeonCache  string

	jobIds []cron.EntryID
}

// onStart initializes the service when it's started.
//
// Parameters:
//   - ctx: Context for the initialization process
//
// Returns:
//   - error: Returns nil if startup is successful, otherwise returns an error
func (s *Service) onStart(ctx context.Context) error {
	return nil
}

// onStop performs cleanup when the service is stopped.
//
// Parameters:
//   - ctx: Context for the cleanup process
//
// Returns:
//   - error: Returns nil if shutdown is successful, otherwise returns an error
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

// New creates a new Mythic DungeonData service instance.
//
// Parameters:
//   - api: Blizzard API module for fetching dungeon data
//   - logger: Logger interface for service logging
//   - storage: Storage interface for persisting dungeon data
//
// Returns:
//   - *Service: A new mythic dungeon service instance
func New(api *blizzardModule.Module,

	logger Interface.Logger,
	storage storage.Storage) *Service {
	storage.Migrate(&model.DungeonData{}) // migrate the dungeon table
	return &Service{
		api:     api,
		logger:  logger,
		storage: storage,
		jobIds:  make([]cron.EntryID, 0), // for release job from scheduler
	}
}

// scheduledUpdate runs the periodic update for dungeon data.
// This method is intended to be called by a scheduler.
func (s *Service) scheduledUpdate() {
	ctx := context.Background()
	s.updateDungeonIndex(ctx)
}

// syncFromStorage attempts to load dungeon data from the storage system.
// Returns true if valid data was loaded, false if data needs to be refreshed.
//
// Parameters:
//   - ctx: Context for the storage operations
//
// Returns:
//   - bool: True if data was successfully loaded from storage, false otherwise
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

// updateDungeonIndex fetches and updates the list of mythic dungeons.
// For each dungeon in the list, it updates the details in parallel.
//
// Parameters:
//   - ctx: Context for the API requests
func (s *Service) updateDungeonIndex(ctx context.Context) {

	if s.syncFromStorage(ctx) {
		s.logger.Infof("dungeons found in storage, no need to update")
		return
	}

	buf := s.api.Data.MythicKeystoneDungeonsIndex(ctx)
	var Data struct {
		Dungeons []*model.DungeonData `json:"dungeons"`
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

// updateDungeonDetails fetches and updates detailed information for a specific dungeon.
// This includes keystone upgrade times and additional details from the API.
//
// Parameters:
//   - ctx: Context for the API requests
//   - dungeon: The dungeon model to update with details
func (s *Service) updateDungeonDetails(ctx context.Context, dungeon *model.DungeonData) {
	buf := s.api.Data.MythicKeystoneDungeon.MythicKeystoneDungeon(ctx, dungeon.Id)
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

// updateDungeonAssets fetches and updates media assets for a dungeon.
// This includes images and other visual resources.
//
// Parameters:
//   - ctx: Context for the API requests
//   - dungeon: The dungeon model to update with asset information
func (s *Service) updateDungeonAssets(ctx context.Context, dungeon *model.DungeonData) {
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

// updateDungeonDescription fetches and updates the description for a dungeon.
//
// Parameters:
//   - ctx: Context for the API requests
//   - dungeon: The dungeon model to update with description information
func (s *Service) updateDungeonDescription(ctx context.Context, dungeon *model.DungeonData) {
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
		Encounters  []struct {
			Id   int    `json:"id"`
			Name string `json:"name"`
			Key  struct {
				Href string `json:"href"`
			} `json:"key"`
		} `json:"encounters"`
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

// SeasonDungeons retrieves the list of dungeons active in the current Mythic+ season.
//
// Parameters:
//   - ctx: Context for the operation
//
// Returns:
//   - []*model.DungeonData: List of season-active dungeons
func (s *Service) SeasonDungeons(ctx context.Context) []*model.DungeonData {
	if s.seasonDungeon == nil {
		s.storage.GetDB().(*gorm.DB).Where("is_tracked = true").Find(&s.seasonDungeon)
	}
	return s.seasonDungeon
}

// AllMythicDungeon retrieves the complete list of all Mythic dungeons.
//
// Parameters:
//   - ctx: Context for the operation
//
// Returns:
//   - []*model.DungeonData: Complete list of all dungeons
func (s *Service) AllMythicDungeon(ctx context.Context) []*model.DungeonData {
	if s.allDungeons == nil {
		s.syncFromStorage(ctx)
	}
	return s.allDungeons
}
