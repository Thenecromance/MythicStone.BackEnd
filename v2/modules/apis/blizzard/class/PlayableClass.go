package class

import (
	"MythicStone/v2/modules/apis/blizzard"
	"strconv"
)

type ClassApi struct {
	blizzard.BaseApi
}

func (c *ClassApi) ClassesIndex() string {
	return c.Request("index", "static")
}

func (c *ClassApi) Class(classId int) string {
	sub := "/" + strconv.Itoa(classId)
	return c.Request(sub, "static")
}

func (c *ClassApi) ClassMedia(classId int) string {
	sub := "/" + strconv.Itoa(classId) + "/media"
	return c.Request(sub, "static")
}
