package playerservice

import (
	"context"

	"go.uber.org/fx"
)

type Service struct {
}

func New(lc fx.Lifecycle) *Service {
	s := &Service{}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Initialize the service
			return nil
		},
		OnStop: func(ctx context.Context) error {
			// Cleanup the service
			return nil
		},
	})
	return s
}
