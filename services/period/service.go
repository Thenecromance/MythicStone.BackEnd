// Path: period
package periodservice

import (
	"MythicStone/Interface"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	"context"
	"sync"

	"github.com/bytedance/sonic"
	"github.com/robfig/cron/v3"
)

type Service struct {
	jobsId []cron.EntryID
	logger Interface.Logger
	api    *blizzardModule.Module

	//
	rwLock sync.RWMutex
	//
	periodId int
}

/* func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
} */

// Period retrieves the current Mythic+ period ID.
// This method is thread-safe.
//
// Returns:
//   - int: The current period ID
func (s *Service) Period() int {
	s.rwLock.RLock()
	defer s.rwLock.RUnlock()

	return s.periodId

}

// updatePeriod fetches the current period information from the Blizzard API.
// Updates the service's period ID with the current value.
func (s *Service) updatePeriod() {
	s.logger.Info("update period...")

	buf := s.api.Data.MythicKeystonePeriodsIndex(context.Background())

	var PeriodIndex struct {
		Periods []struct {
			Id int `json:"id"`
		} `json:"periods"`
		CurrentPeriod struct {
			Id int `json:"id"`
		} `json:"current_period"`
	}
	sonic.Unmarshal(buf, &PeriodIndex)

	{
		s.rwLock.Lock()
		defer s.rwLock.Unlock()
		s.periodId = PeriodIndex.CurrentPeriod.Id
	}
	s.logger.Infof("current period id: %d", s.periodId)

}

// New creates a new Period service instance.
//
// Returns:
//   - *Service: A new period service instance
func New() *Service {
	return &Service{
		jobsId: make([]cron.EntryID, 0),
	}
}
