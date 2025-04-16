package blizzardModule

import (
	"MythicStone/v2/modules/remote/blizzard/helper"
	scheduleModule "MythicStone/v2/modules/schedule"
	zapModule "MythicStone/v2/modules/zap"
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/spf13/viper"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

const (
	tag           = "api.blizzard"
	url_formatter = "https://%s.api.blizzard.com/data/wow/%s?namespace=%s&locale=%s"
)

var requestHandler = func(path, nspc string) []byte {
	return nil
}

func init() {
	viper.SetDefault(tag+".region", "us")
	viper.SetDefault(tag+".locale", "en_US")
}

type Module struct {
	_logger *zap.SugaredLogger

	authLock      sync.RWMutex
	auth_url      string
	client_id     string
	client_secret string

	token string

	region string
	locale string
	cli    *helper.RatedClient

	PlayableClass
	PlayableRace
	Specialization
	MythicDungeon
}

func (m *Module) makeRequest(region, locale, path, nspc string) *http.Request {
	m.authLock.RLock()
	defer m.authLock.RUnlock()
	namespace := fmt.Sprintf("%s-us", nspc)
	// Construct the URL using the provided parameters.
	url := fmt.Sprintf(url_formatter, region, path, namespace, locale)

	m._logger.Debugf("build blizzard api url: %s", url)
	// Create a new HTTP GET request.
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		// Handle error (e.g., log it or return it).
		return nil
	}

	// Set the necessary headers for the request.
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", m.token))
	return req
}

func (m *Module) do(path, nspc string) []byte {
	req := m.makeRequest(m.region, m.locale, path, nspc)

	buf, err := m.cli.Do(req)
	if err != nil {
		m._logger.Error(err)
		return nil
	}
	if buf == nil {
		m._logger.Error("request blizzard api error")
		return nil
	}
	return buf
}

func New(lc fx.Lifecycle,
	logger *zapModule.Module,
	schedule *scheduleModule.Module,
) *Module {
	m := &Module{
		_logger: logger.SugaredLogger(),
		cli:     helper.NewRatedClient(),
	}
	m.region = viper.GetString(tag + ".region")
	m.locale = viper.GetString(tag + ".locale")
	m.auth_url = viper.GetString(tag + ".auth_url")
	m.client_id = viper.GetString(tag + ".client_id")
	m.client_secret = viper.GetString(tag + ".client_secret")
	requestHandler = m.do
	m.authorization()
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {

			schedule.AddSchedule("0 0 */23 * * ?", m.authorization)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})

	return m
}
