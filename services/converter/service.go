package converterservice

import (
	"MythicStone/Interface"
	"MythicStone/models/game_models"
	"MythicStone/modules/storage"
	blizzardModule "MythicStone/modules/thirdparty/blizzard"
	cnModule "MythicStone/modules/thirdparty/cn"
	"MythicStone/services/converter/models"
	"context"
	"sync"

	"github.com/bytedance/sonic"
)

type Service struct {
	logger Interface.Logger
	store  storage.Storage

	initWG sync.WaitGroup

	api   *blizzardModule.Module
	cnapi *cnModule.Module

	classes         []models.Class
	races           []models.Race
	dungeons        []models.Dungeon
	specializations []models.Specialization
	servers         []*game_models.Server
}

// onStart initializes the service by fetching and converting all required data concurrently.
//
//	ctx: The context for the initialization process.
//	return: An error if any of the initialization tasks fail.
func (s *Service) onStart(ctx context.Context) error {

	initFun := []func(context.Context){
		s.requestClassConvert,
		s.requestRaceConvert,
		s.requestDungeonConvert,
		s.requestServerConvert,
		s.requestSpecializationConvert,
	}

	s.initWG.Add(len(initFun))

	for _, fun := range initFun {
		go func(f func(context.Context)) {
			defer s.initWG.Done()
			f(ctx)
		}(fun)
	}

	s.initWG.Wait()
	return nil
}

// onStop is a placeholder for cleanup logic when stopping the service.
//
//	ctx: The context for the cleanup process.
//	return: An error if any cleanup tasks fail.
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

// --------- result unmarshal ---------

// requestClassConvert fetches and converts the list of playable classes from the API.
//
//	ctx: The context for the API request.
func (s *Service) requestClassConvert(ctx context.Context) {

	list_buf := s.api.Data.PlayableClassesIndex(ctx)

	var response struct {
		Classes []models.Class `json:"classes"`
	}

	if err := sonic.Unmarshal(list_buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal class list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("class list: %v", response.Classes)
	s.classes = response.Classes
}

// requestRaceConvert fetches and converts the list of playable races from the API.
//
//	ctx: The context for the API request.
func (s *Service) requestRaceConvert(ctx context.Context) {

	list_buf := s.api.Data.PlayableRacesIndex(ctx)

	var response struct {
		Races []models.Race `json:"races"`
	}

	if err := sonic.Unmarshal(list_buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal races list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("races list: %v", response.Races)
	s.races = response.Races

}

// requestDungeonConvert fetches and converts the list of mythic dungeons from the API.
//
//	ctx: The context for the API request.
func (s *Service) requestDungeonConvert(ctx context.Context) {

	list_buf := s.api.Data.MythicKeystoneDungeonsIndex(ctx)
	var response struct {
		Dungeons []models.Dungeon `json:"dungeons"`
	}

	if err := sonic.Unmarshal(list_buf, &response); err != nil {
		s.logger.Info(string(list_buf))
		s.logger.Errorf("failed to unmarshal dungeons list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("class list: %v", response.Dungeons)
	s.dungeons = response.Dungeons
}

// requestServerConvert is a placeholder for fetching and converting server data from the API.
//
//	ctx: The context for the API request.
func (s *Service) requestServerConvert(ctx context.Context) {
	if s.servers == nil {
		list, err := s.cnapi.ServerList(ctx)
		if err != nil {
			s.logger.Errorf("failed to fetch server list: %v", err)
			return
		}
		s.servers = list
	}
}

// requestSpecializationConvert fetches and converts the list of specializations from the API.
//
//	ctx: The context for the API request.
func (s *Service) requestSpecializationConvert(ctx context.Context) {

	list_buf := s.api.Data.PlayableSpecializationsIndex(ctx)
	var response struct {
		Specializations []models.Specialization `json:"character_specializations"`
	}
	if err := sonic.Unmarshal(list_buf, &response); err != nil {
		s.logger.Errorf("failed to unmarshal specializations list: %v", err)
	}
	// response.Classes

	s.logger.Debugf("specializations list: %v", response.Specializations)
	s.specializations = response.Specializations
}

// ------------- convert functions ---------

// ClassIdToName converts a class ID to its corresponding name.
//
//	classId: The ID of the class to convert.
//	return: The name of the class, or "unknown" if not found.
func (s *Service) ClassIdToName(classId int) string {
	s.initWG.Wait()
	if len(s.classes) == 0 {
		s.logger.Error("class list is empty")
		return "unknown"
	}

	for _, class := range s.classes {
		if class.ID == classId {
			return class.Name
		}
	}
	return "unknown"
}

// ClassNameToId converts a class name to its corresponding ID.
//
//	className: The name of the class to convert.
//	return: The ID of the class, or -1 if not found.
func (s *Service) ClassNameToId(className string) int {
	s.initWG.Wait()
	if len(s.classes) == 0 {
		s.logger.Error("class list is empty")
		return -1
	}

	for _, class := range s.classes {
		if class.Name == className {
			return class.ID
		}
	}
	return -1
}

// RaceIdToName converts a race ID to its corresponding name.
//
//	id: The ID of the race to convert.
//	return: The name of the race, or "unknown" if not found.
func (s *Service) RaceIdToName(id int) string {
	s.initWG.Wait()
	if len(s.races) == 0 {
		s.logger.Error("race list is empty")
		return "unknown"
	}

	for _, race := range s.races {
		if race.ID == id {
			return race.Name
		}
	}
	return "unknown"
}

// RaceNameToId converts a race name to its corresponding ID.
//
//	name: The name of the race to convert.
//	return: The ID of the race, or -1 if not found.
func (s *Service) RaceNameToId(name string) int {
	s.initWG.Wait()
	if len(s.races) == 0 {
		s.logger.Error("race list is empty")
		return -1
	}
	for _, race := range s.races {
		if race.Name == name {
			return race.ID
		}
	}
	return -1
}

// DungeonIdToName converts a dungeon ID to its corresponding name.
//
//	id: The ID of the dungeon to convert.
//	return: The name of the dungeon, or "unknown" if not found.
func (s *Service) DungeonIdToName(id int) string {
	s.initWG.Wait()
	if len(s.dungeons) == 0 {
		s.logger.Error("Dungeon list is empty")
		return "unknown"
	}

	for _, dungeon := range s.dungeons {
		if dungeon.ID == id {
			return dungeon.Name
		}
	}
	return "unknown"
}

// DungeonNameToId converts a dungeon name to its corresponding ID.
//
//	name: The name of the dungeon to convert.
//	return: The ID of the dungeon, or -1 if not found.
func (s *Service) DungeonNameToId(name string) int {
	s.initWG.Wait()
	if len(s.dungeons) == 0 {
		s.logger.Error("Dungeon list is empty")
		return -1
	}

	for _, dungeon := range s.dungeons {
		if dungeon.Name == name {
			return dungeon.ID
		}
	}
	return -1
}

// SpecIdToName converts a specialization ID to its corresponding name.
//
//	id: The ID of the specialization to convert.
//	return: The name of the specialization, or "unknown" if not found.
func (s *Service) SpecIdToName(id int) string {
	s.initWG.Wait()
	if len(s.specializations) == 0 {
		s.logger.Error("specializations list is empty")
		return "unknown"
	}

	for _, spec := range s.specializations {
		if spec.ID == id {
			return spec.Name
		}
	}
	return "unknown"
}

// SpecNameToId converts a specialization name to its corresponding ID.
//
//	name: The name of the specialization to convert.
//	return: The ID of the specialization, or -1 if not found.
func (s *Service) SpecNameToId(name string) int {
	s.initWG.Wait()
	if len(s.specializations) == 0 {
		s.logger.Error("specializations list is empty")
		return -1
	}

	for _, spec := range s.specializations {
		if spec.Name == name {
			return spec.ID
		}
	}
	return -1
}

// ServerNameToSlug converts a server name to its corresponding slug.
//
//	name: The name of the server to convert.
//	return: The slug of the server, or the input name if not found.
func (s *Service) ServerNameToSlug(name string) string {
	s.initWG.Wait()
	if len(s.servers) == 0 {
		s.logger.Error("server  list is empty")
		return name
	}

	for _, server := range s.servers {
		if server.Name == name {
			return server.Slug
		}
	}
	return name
}

// ServerSlugToName converts a server slug to its corresponding name.
//
//	slug: The slug of the server to convert.
//	return: The name of the server, or the input slug if not found.
func (s *Service) ServerSlugToName(slug string) string {
	s.initWG.Wait()

	if len(s.servers) == 0 {
		s.logger.Error("server  list is empty")
		return slug
	}

	for _, server := range s.servers {
		if server.Slug == slug {
			return server.Name
		}
	}
	return slug
}
