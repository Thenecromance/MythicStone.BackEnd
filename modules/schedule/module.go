package scheduleModule

import (
	"MythicStone/Interface"
	"context"

	"github.com/robfig/cron/v3"
)

type Module struct {
	logger   Interface.Logger
	schedule *cron.Cron
}

func (m *Module) AddSchedule(spec string, job func()) (cron.EntryID, error) {
	return m.schedule.AddFunc(spec, job)
}

func (m *Module) RemoveSchedule(id cron.EntryID) {
	m.schedule.Remove(id)
}
func (m *Module) onStart(ctx context.Context) error {
	m.logger.Info("initialize schedule modules...")
	m.schedule.Start()
	return nil
}

func (m *Module) onStop(ctx context.Context) error {
	m.logger.Info("stop schedule modules...")
	m.schedule.Stop()
	return nil
}
