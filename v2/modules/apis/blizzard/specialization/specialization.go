package specialization

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

const path = "playable-specialization"

type SpecializationApi struct {
}

func (s *SpecializationApi) Index() {
	const sub = "index"
	req := helper.NewReqeust("GET", path, sub, "static")
}

func (s *SpecializationApi) Specialization(specializationId int) {
	sub := "/" + strconv.FormatInt(int64(specializationId), 10)
	req := helper.NewReqeust("GET", path, sub, "static")
}
func (s *SpecializationApi) SpecializationMedia(specializationId int) {
	// todo : this path is not correct
	sub := "/" + strconv.FormatInt(int64(specializationId), 10) + "/media"
	req := helper.NewReqeust("GET", path, sub, "static")
}
