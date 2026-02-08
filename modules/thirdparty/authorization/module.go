// Package authorization implements authorization

package authorization

import (
	"MythicStone/Interface"
	"bytes"
	"context"
	"errors"
	"github.com/bytedance/sonic"
	"github.com/spf13/viper"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const ModuleVersion = "0.1.0"

type Module struct {
	logger       Interface.Logger
	lock         sync.RWMutex // using sync.RWMutex for thread-safe access
	authUrl      string
	clientId     string
	clientSecret string

	token string // holding the token here
}

func New(_logger Interface.Logger) *Module {
	return &Module{

		logger: _logger,
	}
}

func (m *Module) Start(ctx context.Context) error {

	// just let client to decide when to call this method
	m.authUrl = viper.GetString("api.blizzard.auth_url")
	m.clientId = viper.GetString("api.blizzard.client_id")
	m.clientSecret = viper.GetString("api.blizzard.client_secret")
	if m.authUrl == "" || m.clientId == "" || m.clientSecret == "" {
		m.logger.Error("blizzard api config is empty")
		return errors.New("blizzard api config is empty")
	}

	// use 30s deadline for authorization
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(30*time.Second))
	defer cancel()

	success, err := m.Authorize(ctx)
	if !success || err != nil {
		m.logger.Errorf("blizzard api authorization failed: %v", err)
		return errors.New("blizzard api authorization failed")
	}

	m.logger.Info("blizzard api can be used now")
	return nil
}

func (m *Module) Stop(ctx context.Context) error {

	return nil
}

func (m *Module) Authorize(ctx context.Context) (sucess bool, err error) {
	m.logger.Debug("start to authorization blizzard api...")
	start := time.Now()
	defer func() {
		now := time.Now()
		m.logger.Infof("blizzard api authorization took %s", now.Sub(start))
	}()
	m.lock.Lock()
	defer m.lock.Unlock()

	data := url.Values{}
	data.Set("grant_type", "client_credentials") // just temp to use client authorization

	body := bytes.NewBufferString(data.Encode())
	req, _ := http.NewRequest("POST", m.authUrl, body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	m.logger.Debugf("blizzard api authorization request: %s", req.URL.String())
	req.SetBasicAuth(m.clientId, m.clientSecret)
	cli := &http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		m.logger.Errorf("blizzard api authorization error: %v", err)
		return
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	m.logger.Debugf("blizzard api authorization response: %s", string(buf))

	var response struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"` // no need to care about this so far
		ExpiresIn   int    `json:"expires_in"`
	}
	err = sonic.Unmarshal(buf, &response)
	if err != nil {
		return
	}

	m.token = response.AccessToken
	m.logger.Debugf("blizzard api authorization success, access token: %s", m.token)

	return true, nil
}

func (m *Module) Refresh(ctx context.Context) (success bool, err error) {

	// where is the refresh logic?
	return
}

func (m *Module) Invalidate(ctx context.Context) (success bool, err error) {
	// todo: implement invalidate logic but seems like this not necessary
	return
}

func (m *Module) GetAccessToken(ctx context.Context) (token string, err error) {
	m.lock.RLock() // read lock
	defer m.lock.RUnlock()

	return m.token, nil
}
