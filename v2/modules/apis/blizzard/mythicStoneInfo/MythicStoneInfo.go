package mythicstoneinfo

import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/modules/apis/blizzard/helper"
	"net/http"
)

const path = "mythic-keystone"

type MythicKeystoneDungeon struct {
	doRequest func(*http.Request) string
	logger    Interface.ILogger
}

func (m *MythicKeystoneDungeon) Init(handler func(*http.Request) string, logger Interface.ILogger) {
	m.doRequest = handler
	m.logger = logger
}

func (m *MythicKeystoneDungeon) Index() string {
	const sub = "index"
	req := helper.NewReqeust("GET", path, sub, "static")
	return m.doRequest(req)
}
