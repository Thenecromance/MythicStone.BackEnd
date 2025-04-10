package mythicstoneinfo

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

func (m *MythicStoneInfo) SeasonIndex() {
	const sub = "season/index"
	req := helper.NewReqeust("GET", path, sub, "dynamic")
}

func (m *MythicStoneInfo) SeasonInfo(season int) {
	sub := "season/" + strconv.FormatInt(int64(season), 10)
	req := helper.NewReqeust("GET", path, sub, "dynamic")
}
