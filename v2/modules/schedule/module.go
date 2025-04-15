package scheduleModule

import (
	zapModule "MythicStone/v2/modules/zap"
	"context"

	"github.com/robfig/cron/v3"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Module struct {
	_logger  *zap.SugaredLogger
	schedule *cron.Cron
}

func (m *Module) AddSchedule(spec string, job func()) (cron.EntryID, error) {
	return m.schedule.AddFunc(spec, job)
}

func (m *Module) RemoveSchedule(id cron.EntryID) {
	m.schedule.Remove(id)
}
func (m *Module) Start() {
	m.schedule.Start()
}

func (m *Module) Stop() {
	m.schedule.Stop()
}

func New(lc fx.Lifecycle, logger *zapModule.Module) *Module {
	m := &Module{
		_logger:  logger.SugaredLogger(),
		schedule: cron.New(cron.WithSeconds()),
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			m._logger.Info("initialize schedule modules...")
			m.schedule.Start()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			m._logger.Info("stop schedule modules...")
			m.schedule.Stop()
			return nil
		},
	})

	return m
}
