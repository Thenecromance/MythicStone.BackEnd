package cnModule

import (
	"MythicStone/models/game_models"
	"context"
	"net/http"

	"github.com/bytedance/sonic"
)

func (m *Module) KeyStone(ctx context.Context, token string) (dungeons *game_models.DungeonSeason, err error) {
	if token == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}

	target, err := m.apiBuilder("mythic_keystone_season", token)
	if err != nil {
		m.logger.Error(err)
		return
	}

	req, _ := http.NewRequest("GET", target.String(), nil)

	buf := m.webApiRequest(ctx, req)
	if buf == nil {
		return nil, ErrorResponseBufNil
	}

	//----------------- data process -----------------
	var response struct {
		Code int                        `json:"code"`
		Data *game_models.DungeonSeason `json:"data"`
	}
	if response.Code == 30004 {
		return nil, ErrorResponseNotFound
	} else if response.Code != 0 {
		//20012 todo
		err = ErrorResponseCodeNotZero
		m.logger.Errorf("request failed with code: %d, response: %s", response.Code, string(buf))
		return nil, err
	}
	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	dungeons = response.Data
	return
}

func (m *Module) Period(ctx context.Context, token string) (dungeons *game_models.PeriodDungeon, err error) {
	if token == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}

	target, err := m.apiBuilder("mythic_keystone_profile", token)
	if err != nil {
		m.logger.Error(err)
		return
	}

	req, _ := http.NewRequest("GET", target.String(), nil)

	buf := m.webApiRequest(ctx, req)
	if buf == nil {
		return nil, ErrorResponseBufNil
	}

	//----------------- data process -----------------
	var response struct {
		Code int                        `json:"code"`
		Data *game_models.PeriodDungeon `json:"data"`
	}
	if response.Code == 30004 {
		return nil, ErrorResponseNotFound
	} else if response.Code != 0 {
		//20012 todo
		err = ErrorResponseCodeNotZero
		m.logger.Errorf("request failed with code: %d, response: %s", response.Code, string(buf))
		return nil, err
	}
	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	dungeons = response.Data
	return
}
