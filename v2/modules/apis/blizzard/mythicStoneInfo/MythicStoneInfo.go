package mythicstoneinfo

import "MythicStone/v2/modules/apis/blizzard/helper"

const path = "mythic-keystone"

type MythicStoneInfo struct{}

func (m *MythicStoneInfo) Index() {
	// not necessary methods
	const sub = "index"
	req := helper.NewReqeust("GET", path, sub, "static")
}
