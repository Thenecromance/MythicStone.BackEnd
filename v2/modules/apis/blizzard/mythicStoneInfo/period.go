package mythicstoneinfo

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

func (m *MythicKeystoneDungeon) PeriodIndex() string {
	const sub = "period/index"
	req := helper.NewReqeust("GET", path, sub, "dynamic")
	return m.doRequest(req)
}

func (m *MythicKeystoneDungeon) Period(periodId int) string {
	sub := "period/" + strconv.FormatInt(int64(periodId), 10)
	req := helper.NewReqeust("GET", path, sub, "dynamic")
	return m.doRequest(req)
}
