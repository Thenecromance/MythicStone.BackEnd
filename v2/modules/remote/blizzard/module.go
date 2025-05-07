package blizzardModule

import (
	"MythicStone/v2/modules/remote/blizzard/helper"
	"context"
	"fmt"
	"net/http"
	"sync"

	"go.uber.org/zap"
)

const (
	tag           = "api.blizzard"
	url_formatter = "https://%s.api.blizzard.com/data/wow/%s?namespace=%s&locale=%s"
)

var requestHandler = func(ctx context.Context, path, nspc string) []byte {
	return nil
}

func init() {
	DefaultConfig()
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

func (m *Module) makeRequest(ctx context.Context, region, locale, path, nspc string) *http.Request {
	m.authLock.RLock()
	defer m.authLock.RUnlock()
	namespace := fmt.Sprintf("%s-%s", nspc, region)
	// Construct the URL using the provided parameters.
	url := fmt.Sprintf(url_formatter, region, path, namespace, locale)

	m._logger.Debugf("build blizzard api url: %s", url)
	// Create a new HTTP GET request.
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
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

func (m *Module) do(ctx context.Context, path, nspc string) []byte {
	req := m.makeRequest(ctx, m.region, m.locale, path, nspc)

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
