package blizzardModule

import (
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sync"

	"github.com/spf13/viper"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

const (
	tag = "api.blizzard"
)

type Module struct {
	_logger *zap.SugaredLogger

	authLock      sync.RWMutex
	auth_url      string
	client_id     string
	client_secret string

	token string

	playableClass PlayableClass
}

func (m *Module) parseToken(buf []byte) {
	var response struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}

	err := json.Unmarshal(buf, &response)
	if err != nil {
		return
	}

	m.token = response.AccessToken
}

func (m *Module) Authorization() {
	m.authLock.Lock()
	defer m.authLock.Unlock()

	m._logger.Debug("start to authorization blizzard api...")
	m.auth_url = viper.GetString(tag + ".url")
	m.client_id = viper.GetString(tag + ".client_id")
	m.client_secret = viper.GetString(tag + ".client_secret")

	if m.auth_url == "" || m.client_id == "" || m.client_secret == "" {
		m._logger.Error("blizzard api config is empty")
		return
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials") // just temp to use client authorization
	body := bytes.NewBufferString(data.Encode())

	req, _ := http.NewRequest("POST", m.auth_url, body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	req.SetBasicAuth(m.client_id, m.client_secret)
	cli := &http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	m.parseToken(buf)
}

func New(lc fx.Lifecycle,
	logger *zapModule.Module,
	schedule *scheduleModule.Module,
) *Module {
	m := &Module{
		_logger: logger.SugaredLogger(),
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			schedule.AddSchedule("0 0 */23 * * ?", m.Authorization)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})

	return m
}
