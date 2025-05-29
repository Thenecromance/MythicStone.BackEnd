//go:build fx
// +build fx

package system_watcher

import (
	"context"
)

// Invoker 服务调用器
func Invoker(s *Service) {
	// 服务自启动逻辑
	if err := s.onStart(context.Background()); err != nil {
		panic(err)
	}
}
