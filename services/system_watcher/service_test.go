package system_watcher_test

import (
	"MythicStone/services/system_watcher"
	"context"
	"testing"

	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"
)

func TestServiceLifecycle(t *testing.T) {
	testApp := fxtest.New(t,
		fx.Provide(
			// 提供mock依赖
			func() *zap.Logger {
				return zap.NewNop()
			},
		),
		fx.Invoke(func(s *system_watcher.Service) {
			// 测试逻辑
		}),
	)

	if err := testApp.Start(context.Background()); err != nil {
		t.Fatalf("failed to start: %v", err)
	}
	defer testApp.Stop(context.Background())
}
