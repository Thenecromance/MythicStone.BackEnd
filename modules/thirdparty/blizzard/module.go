package blizzardModule

import (
	"MythicStone/Interface"
	data "MythicStone/modules/thirdparty/blizzard/api/wow/DataService"
	profile "MythicStone/modules/thirdparty/blizzard/api/wow/ProfileService"
	"MythicStone/modules/thirdparty/blizzard/helper"
	"context"
	"errors"
	"fmt"
	"golang.org/x/sync/singleflight"
	"net/http"
	"sync"
)

const (
	tag           = "api.blizzard"
	url_formatter = "https://%s.api.blizzard.com/data/wow/%s?namespace=%s&locale=%s"
)

func init() {
	DefaultConfig()
}

type Module struct {
	logger Interface.Logger

	authLock     sync.RWMutex
	authUrl      string
	clientId     string
	clientSecret string

	token string

	region string
	locale string
	cli    *helper.RatedClient

	Data    *data.Api
	Profile *profile.Api

	flightGroup singleflight.Group
}

func (m *Module) makeRequest(ctx context.Context, region, locale, path, nspc string) *http.Request {
	m.authLock.RLock()
	defer m.authLock.RUnlock()
	namespace := fmt.Sprintf("%s-%s", nspc, region)
	// Construct the URL using the provided parameters.
	url := fmt.Sprintf(url_formatter, region, path, namespace, locale)

	m.logger.Debugf("build blizzard api url: %s", url)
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
	buf, err, _ := m.flightGroup.Do(path+nspc, func() (interface{}, error) {
		req := m.makeRequest(ctx, m.region, m.locale, path, nspc)
		buf, err := m.cli.Do(req)
		if err != nil {
			m.logger.Error(err)
			return nil, err
		}
		if buf == nil {
			m.logger.Error("request blizzard api error")
			return nil, errors.New("request blizzard api error")
		}

		return buf, nil
	})

	if err != nil {
		return nil
	}
	return buf.([]byte)
}
