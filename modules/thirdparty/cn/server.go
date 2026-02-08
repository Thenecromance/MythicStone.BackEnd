package cnModule

import (
	"MythicStone/models/game_models"
	"context"
	"net/http"

	"github.com/bytedance/sonic"
)

func (m *Module) ServerList(ctx context.Context) (serverlist []*game_models.Server, err error) {
	api := "https://api.cc.163.com/v1/mixteamcoop/wow_formal/serverList"
	req, _ := http.NewRequest("GET", api, nil)
	buf := m.ccRequest(ctx, req)
	if buf == nil {
		return nil, ErrorResponseBufNil
	}

	var response struct {
		Data []game_models.Server `json:"data"`
	}
	sonic.Unmarshal(buf, &response)

	serverlist = make([]*game_models.Server, len(response.Data))
	for i, server := range response.Data {
		serverlist[i] = &server
	}
	return

}
