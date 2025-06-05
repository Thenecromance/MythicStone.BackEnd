// Package rated_client implements rated_client

package rated_client

import (
	"MythicStone/Interface"
	"context"
	"fmt"
	"golang.org/x/time/rate"
	"io"
	"net/http"
)

const ModuleVersion = "0.1.0"

// Module 核心模块结构
type Module struct {

	// 添加模块依赖字段
	client  *http.Client
	limiter *rate.Limiter

	auth Interface.Authenticator
}

// New 创建模块实例
func New(_auth Interface.Authenticator) *Module {
	return &Module{
		auth:   _auth,
		client: &http.Client{},
	}
}

// Start 模块启动逻辑
func (m *Module) Start(ctx context.Context) error {

	return nil
}

// Stop 模块停止逻辑
func (m *Module) Stop(ctx context.Context) error {

	return nil
}

func (m *Module) Do(req *http.Request) ([]byte, error) {
	// Wait for permission from the rate limiter.
	if err := m.limiter.Wait(req.Context()); err != nil {
		return nil, err
	}

	if m.auth != nil { // means this client need authorization
		token, _ := m.auth.GetAccessToken(req.Context())
		if token == "" {
			// add logger here
			return nil, fmt.Errorf("%s required authorization, but token is empty", req.URL.Path)
		}
		req.Header.Set("Authenticator", "Bearer "+token)
	}

	// Perform the HTTP request.
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read and return the response body.
	return io.ReadAll(resp.Body)

}
