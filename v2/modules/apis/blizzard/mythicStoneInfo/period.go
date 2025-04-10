package mythicstoneinfo

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

func (m *MythicStoneInfo) PeriodIndex() {
	const sub = "period/index"
	req := helper.NewReqeust("GET", path, sub, "dynamic")
}

func (m *MythicStoneInfo) Period(periodId int) {
	sub := "period/" + strconv.FormatInt(int64(periodId), 10)
	req := helper.NewReqeust("GET", path, sub, "dynamic")
}
