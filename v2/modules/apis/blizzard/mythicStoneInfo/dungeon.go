package mythicstoneinfo

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
)

func (m *MythicKeystoneDungeon) DungeonIndex() string {
	const sub = "dungeon/index"
	req := helper.NewReqeust("GET", path, sub, "dynamic")
	return m.doRequest(req)
}

func (m *MythicKeystoneDungeon) Dungeon(dungeonId int) string {
	sub := "dungeon/" + strconv.FormatInt(int64(dungeonId), 10)
	req := helper.NewReqeust("GET", path, sub, "dynamic")
	return m.doRequest(req)
}
