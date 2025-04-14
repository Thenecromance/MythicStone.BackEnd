package specialization

import (
	"MythicStone/v2/modules/apis/blizzard"
	"strconv"
)

type SpecializationApi struct {
	blizzard.BaseApi
}

func (s *SpecializationApi) Index() string {
	return s.Request("index", "static")
}

func (s *SpecializationApi) Specialization(specializationId int) string {
	sub := "/" + strconv.Itoa(specializationId)
	return s.Request(sub, "static")
}

func (s *SpecializationApi) SpecializationMedia(specializationId int) string {
	sub := "/" + strconv.Itoa(specializationId) + "/media"
	return s.Request(sub, "static")
}
