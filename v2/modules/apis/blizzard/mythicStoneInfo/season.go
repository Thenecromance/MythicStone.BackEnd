package mythicstoneinfo

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

func (m *MythicKeystoneDungeon) SeasonIndex() string {
	const sub = "season/index"
	req := helper.NewReqeust("GET", path, sub, "dynamic")
	return m.doRequest(req)
}

func (m *MythicKeystoneDungeon) SeasonInfo(season int) string {
	sub := "season/" + strconv.FormatInt(int64(season), 10)
	req := helper.NewReqeust("GET", path, sub, "dynamic")
	return m.doRequest(req)
}
