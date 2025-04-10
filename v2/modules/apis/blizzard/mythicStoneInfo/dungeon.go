package mythicstoneinfo

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

func (m *MythicStoneInfo) DungeonIndex() {
	const sub = "dungeon/index"
	req := helper.NewReqeust("GET", path, sub, "dynamic")
}

func (m *MythicStoneInfo) Dungeon(dungeonId int) {
	sub := "dungeon/" + strconv.FormatInt(int64(dungeonId), 10)
	req := helper.NewReqeust("GET", path, sub, "dynamic")
}
