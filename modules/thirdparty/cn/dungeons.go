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
		Data *game_models.DungeonSeason `json:"data"`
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
		Data *game_models.PeriodDungeon `json:"data"`
	}
	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	dungeons = response.Data
	return
}
