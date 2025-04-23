package cnModule

import (
	"MythicStone/v2/model/gameModel"
	"encoding/json"
	"io"
	"net/http"
)

func (m *Module) ServerList() (serverlist []*gameModel.Server) {
	api := "https://api.cc.163.com/v1/mixteamcoop/wow_formal/serverList"
	req, _ := http.NewRequest("GET", api, nil)

	resp, err := m.cli.Do(req)
	if err != nil {
		m.logger.Error("request failed: ", err)
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		m.logger.Errorf("request failed with status code: %d", resp.StatusCode)
		return nil
	}

	defer resp.Body.Close()
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		m.logger.Error("read response body failed: ", err)
		return nil
	}
	var response struct {
		Data []gameModel.Server `json:"data"`
	}
	json.Unmarshal(buf, &response)

	serverlist = make([]*gameModel.Server, len(response.Data))
	for i, server := range response.Data {
		serverlist[i] = &server
	}
	return

}
