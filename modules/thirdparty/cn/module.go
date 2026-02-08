package cnModule

import (
	"MythicStone/Interface"
	"MythicStone/modules/thirdparty/cn/helper"
	responseModel "MythicStone/modules/thirdparty/cn/model"
	"context"
	"fmt"
	"golang.org/x/sync/singleflight"
	"io"
	"net/http"
	"net/url"

	"github.com/bytedance/sonic"
	"github.com/spf13/viper"
)

var (
	webApi, _ = url.Parse("https://webapi.blizzard.cn")
	ccApi, _  = url.Parse("https://api.cc.163.com")
)

func init() {
	viper.SetDefault("api.cn.token", "") // for search
}

type Module struct {
	cli    *helper.RatedClient
	logger Interface.Logger

	gourp singleflight.Group
}

func (m *Module) request(ctx context.Context, req *http.Request, preProcess func(buf []byte) bool) []byte {

	buf, err, _ := m.gourp.Do(req.URL.String(), func() (interface{}, error) {

		resp, err := m.cli.Do(ctx, req) // tracked here
		if err != nil {
			m.logger.Error("request failed: ", err)
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			m.logger.Errorf("request failed with status code: %d", resp.StatusCode)
			return nil, fmt.Errorf("request failed with status code: %d", resp.StatusCode)
		}

		defer resp.Body.Close()
		buf, err := io.ReadAll(resp.Body)
		if err != nil {
			m.logger.Error("read response body failed: ", err)
			return nil, err
		}

		if preProcess(buf) {
			return buf, nil
		}
		return nil, fmt.Errorf("preProcess failed, response: %s", string(buf))
	})
	if err != nil {
		return nil
	}
	return buf.([]byte)
}

func (m *Module) webApiRequest(ctx context.Context, req *http.Request) []byte {
	return m.request(ctx, req, func(buf []byte) bool {

		// ==========all response will be unmarshal to model.ResponseCode ==========
		var code responseModel.ResponseCode
		if err := sonic.Unmarshal(buf, &code); err != nil {
			m.logger.Warnf("unmarshal response failed: %v, response: %s", err, string(buf))
			return false
		}

		if !code.IsSuccess() {
			m.logger.Warnf("request failed with code: %d, message: %s", code.Code, code.Message)
			return false
		}
		return true
	})
}

func (m *Module) ccRequest(ctx context.Context, req *http.Request) []byte {
	return m.request(ctx, req, func(buf []byte) bool {
		// ==========all response will be unmarshal to model.ResponseCode ==========
		var code struct {
			Code int `json:"code"`
		}
		if err := sonic.Unmarshal(buf, &code); err != nil {
			m.logger.Warnf("unmarshal response failed: %v, response: %s", err, string(buf))
			return false
		}

		if code.Code != 0 {
			var err struct {
				ErrorMessage string `json:"errorMessage"`
			}
			sonic.Unmarshal(buf, &err)

			m.logger.Warnf("request failed with code: %d, message: %s", code.Code, err.ErrorMessage)
			return false
		}
		return true
	})
}

func (m *Module) Search(ctx context.Context, playerName string) (result []responseModel.SearchResult, err error) {
	//----------------- required data process -----------------
	if viper.GetString("api.cn.token") == "" {
		err = ErrorTokenRequired
		m.logger.Error(err)
		return
	}
	if playerName == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}

	//----------------- api process -----------------
	api := webApi
	{

		api = api.JoinPath("wow-armory-server", "api", "search")

		params := url.Values{}
		params.Add("keyword", playerName)
		api.RawQuery = params.Encode()
		m.logger.Debugf("request Url is %s", api.String())
	}

	req, _ := http.NewRequest("GET", api.String(), nil)
	req.AddCookie(&http.Cookie{
		Name:  "blizzard_user_info",
		Value: viper.GetString("api.cn.token"),
	})

	//----------------- request process -----------------
	buf := m.webApiRequest(ctx, req)
	if buf == nil {
		return nil, ErrorResponseBufNil
	}

	//----------------- data process -----------------
	var response struct {
		Data []responseModel.SearchResult `json:"data"`
	}
	if err = sonic.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	result = response.Data
	return
}

func (m *Module) apiBuilder(apiName string, token string) (targetUri *url.URL, err error) {

	if token == "" || apiName == "" {
		err = ErrorArgsMissing
		m.logger.Error(err)
		return
	}

	api := webApi
	{
		targetUri = api.JoinPath("wow-armory-server", "api", "do")

		params := url.Values{}
		params.Add("api", apiName)
		params.Add("token", token)
		targetUri.RawQuery = params.Encode()
	}

	return
}
