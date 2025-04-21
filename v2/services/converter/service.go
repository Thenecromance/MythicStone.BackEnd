package converterservice

import (
	blizzardModule "MythicStone/v2/modules/remote/blizzard"
	"MythicStone/v2/services/converter/models"
	"context"
	"encoding/json"
	"sync"

	"go.uber.org/zap"
)

type Service struct {
	logger *zap.SugaredLogger

	initWG sync.WaitGroup

	api *blizzardModule.Module

	classes         []models.Class
	races           []models.Race
	dungeons        []models.Dungeon
	specializations []models.Specialization
}

func (s *Service) requestClassConvert(ctx context.Context) {

	list_buf := s.api.PlayableClass.Index(ctx)

	var response struct {
		Classes []models.Class `json:"classes"`
	}

	if err := json.Unmarshal(list_buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal class list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("class list: %v", response.Classes)
	s.classes = response.Classes
}

func (s *Service) requestRaceConvert(ctx context.Context) {

	list_buf := s.api.PlayableRace.Index(ctx)

	var response struct {
		Races []models.Race `json:"races"`
	}

	if err := json.Unmarshal(list_buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal races list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("races list: %v", response.Races)
	s.races = response.Races

}

func (s *Service) requestDungeonConvert(ctx context.Context) {

	list_buf := s.api.MythicDungeon.Index(ctx)
	var response struct {
		Dungeons []models.Dungeon `json:"dungeons"`
	}

	if err := json.Unmarshal(list_buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal dungeons list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("class list: %v", response.Dungeons)
	s.dungeons = response.Dungeons
}
func (s *Service) requestServerConvert(ctx context.Context) {

	panic("import cn api later")
}

func (s *Service) requestSpecializationConvert(ctx context.Context) {

	list_buf := s.api.Specialization.Index(ctx)
	var response struct {
		Specializations []models.Specialization `json:"specializations"`
	}
	if err := json.Unmarshal(list_buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal specializations list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("specializations list: %v", response.Specializations)
	s.specializations = response.Specializations
}

func (s *Service) onStart(ctx context.Context) error {

	init_fun := []func(context.Context){
		s.requestClassConvert,
		s.requestRaceConvert,
		s.requestDungeonConvert,
		s.requestServerConvert,
		s.requestSpecializationConvert,
	}

	s.initWG.Add(len(init_fun))

	for _, fun := range init_fun {
		go func(f func(context.Context)) {
			defer s.initWG.Done()
			f(ctx)
		}(fun)
	}

	s.initWG.Wait()
	return nil
}

func (s *Service) onStop(ctx context.Context) error {
	return nil
}
