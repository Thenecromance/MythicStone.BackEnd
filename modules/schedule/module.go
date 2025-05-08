package scheduleModule

import (
	"github.com/robfig/cron/v3"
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
