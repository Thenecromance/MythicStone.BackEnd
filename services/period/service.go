// Path: period
package periodservice

import (
	blizzardModule "MythicStone/modules/remote/blizzard"
	"context"
	"encoding/json"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

type Service struct {
	jobsId []cron.EntryID
	logger *zap.SugaredLogger
	api    *blizzardModule.Module

	//
	PeriodId int
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func (s *Service) Period() {

}

func (s *Service) updatePeriod() {
	s.logger.Info("update period...")

	buf := s.api.Period.Index(context.Background())

	var PeriodIndex struct {
		Periods []struct {
			Id int `json:"id"`
		} `json:"periods"`
		CurrentPeriod struct {
			Id int `json:"id"`
		} `json:"current_period"`
	}
	json.Unmarshal(buf, &PeriodIndex)
	s.PeriodId = PeriodIndex.CurrentPeriod.Id
	s.logger.Infof("current period id: %d", s.PeriodId)

}

func New() *Service {
	return &Service{
		jobsId: make([]cron.EntryID, 0),
	}
}
