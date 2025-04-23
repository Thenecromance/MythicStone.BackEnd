package cnModule

import (
	"MythicStone/v2/modules/remote/cn/helper"
	responseModel "MythicStone/v2/modules/remote/cn/model"
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	"github.com/gocolly/colly/v2"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// const webApi = "https://webapi.blizzard.cn"

var (
	webApi, _ = url.Parse("https://webapi.blizzard.cn")
)

func init() {
	viper.SetDefault("api.cn.token", "")
}

type Module struct {
	cli    *helper.RatedClient
	logger *zap.SugaredLogger

	collector *colly.Collector
}

func (m *Module) request(req *http.Request) []byte {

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

	//==========all response will be unmarshal to model.ResponseCode ==========
	var code responseModel.ResponseCode
	if err := json.Unmarshal(buf, &code); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return nil
	}

	if !code.IsSuccess() {
		m.logger.Errorf("request failed with code: %d, message: %s", code.Code, code.Message)
	}

	// everything is ok , method could return the response
	return buf

}

func (m *Module) Search(playerName string) (result []responseModel.SearchResult, err error) {
	//----------------- required data process -----------------
	if viper.GetString("api.cn.token") == "" {
		err = TokenRequiredError
		m.logger.Error(err)
		return
	}
	if playerName == "" {
		err = ArgsMissingError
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
	buf := m.request(req)
	if buf == nil {
		return
	}

	//----------------- data process -----------------
	var response struct {
		Data []responseModel.SearchResult `json:"data"`
	}
	if err = json.Unmarshal(buf, &response); err != nil {
		m.logger.Errorf("unmarshal response failed: %v, response: %s", err, string(buf))
		return
	}
	result = response.Data
	return
}

func (m *Module) apiBuilder(apiName string, token string) (targetUri *url.URL, err error) {

	if token == "" || apiName == "" {
		err = ArgsMissingError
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
		m.logger.Debugf("request Url is %s", api.String())
	}

	return
}
