package cnModule

import (
	"MythicStone/models/game_models"
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/bytedance/sonic"
)

func (m *Module) CharacterSummary(ctx context.Context, roleName string, realmSlug string) (summary *game_models.Summary, err error, code int) {
	if roleName == "" || realmSlug == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}

	api := webApi
	{
		api = api.JoinPath("wow-armory-server", "api", "index")

		params := url.Values{}
		params.Add("realm_slug", realmSlug)
		params.Add("role_name", roleName)
		api.RawQuery = params.Encode()
	}

	req, _ := http.NewRequest("GET", api.String(), nil)
	buf := m.webApiRequest(ctx, req)
	if buf == nil {
		return nil, ErrorResponseBufNil, 0
	}

	//----------------- data process -----------------
	var response struct {
		Code int                  `json:"code"`
		Data *game_models.Summary `json:"data"`
	}
	if err = sonic.Unmarshal(buf, &response); err != nil {
		code = -1
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	//
	//if response.Code == 30004 {
	//	return nil, ErrorResponseNotFound, 0
	//} else if response.Code != 0 {
	//	//20012 todo
	//	err = ErrorResponseCodeNotZero
	//	m.logger.Errorf("request failed with code: %d, response: %s", response.Code, string(buf))
	//	return nil, err, 0
	//}

	code = response.Code
	summary = response.Data
	return
}

func (m *Module) Equipments(ctx context.Context, token string) (equipments *game_models.Equipment, err error) {
	if token == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}

	target, err := m.apiBuilder("equipment", token)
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
		Code int                    `json:"code"`
		Data *game_models.Equipment `json:"data"`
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
	equipments = response.Data
	return
}

func (m *Module) Static(ctx context.Context, token string) (statics *game_models.Statistics, err error) {
	if token == "" {
		err = ErrorTokenRequired
		m.logger.Error(err)
		return
	}

	target, err := m.apiBuilder("statistics", token)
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
		Code int                     `json:"code"`
		Data *game_models.Statistics `json:"data"`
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
	statics = response.Data
	return
}

func (m *Module) Specialization(ctx context.Context, token string) (achievements *game_models.Specialization, err error) {

	if token == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}

	target, err := m.apiBuilder("specialization", token)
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
		Code int                         `json:"code"`
		Data *game_models.Specialization `json:"data"`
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
	achievements = response.Data
	return
}

func (m *Module) BidAndRoleId(ctx context.Context, roleName string, realmSlug string) (bid, rid int, err error) {
	if roleName == "" || realmSlug == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}
	api := ccApi
	{
		api = api.JoinPath("v1", "mixteamcoop", "wow_formal", "queryRoleReduceProfile")
		params := url.Values{}
		params.Add("roleName", roleName)
		params.Add("serverName", realmSlug)
		api.RawQuery = params.Encode()
		m.logger.Debugf("request Url is %s", api.String())
	}
	req, _ := http.NewRequest("GET", api.String(), nil)
	buf := m.ccRequest(ctx, req)
	if buf == nil {
		return -1, -1, ErrorResponseBufNil
	}

	//----------------- data process -----------------
	response := &game_models.IDSummary{}

	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}

	bid = response.Data.BaseInfo.BnetId
	rid, err = strconv.Atoi(response.Data.BaseInfo.RoleId)
	return
}

func (m *Module) SummaryFromCC(ctx context.Context, roleName string, realmSlug string) (summary *game_models.CCBaseSummary, err error) {
	if roleName == "" || realmSlug == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}
	api := ccApi
	{
		api = api.JoinPath("v1", "mixteamcoop", "wow_formal", "queryRoleReduceProfile")
		params := url.Values{}
		params.Add("roleName", roleName)
		params.Add("serverName", realmSlug)
		api.RawQuery = params.Encode()
	}
	req, _ := http.NewRequest("GET", api.String(), nil)
	buf := m.ccRequest(ctx, req)
	if buf == nil {
		return nil, ErrorResponseBufNil
	}

	//----------------- data process -----------------
	response := &game_models.IDSummary{}

	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}

	/*bid = response.Data.BaseInfo.BnetId
	rid, err = strconv.Atoi(response.Data.BaseInfo.RoleId)*/

	summary = response.Data.BaseInfo
	return
}
