package scheduleModule

import "github.com/robfig/cron/v3"

type Schedule struct {
	*cron.Cron
	entries []cron.EntryID
}

func (s *Schedule) AddJob(spec string, cmd cron.Job) error {
	id, err := s.Cron.AddJob(spec, cmd)

	s.entries = append(s.entries, id)
	return err
}

func (s *Schedule) Run() {
	go s.Cron.Start()
}

func newCron() *cron.Cron {
	chain := cron.WithChain(
	/* 	cron.Recover(logger{}),
	cron.SkipIfStillRunning(logger{}),
	cron.DelayIfStillRunning(logger{}), */
	)

	c := cron.New(chain)

	return c
}

func NewSchedule() *Schedule {
	return &Schedule{
		Cron:    newCron(),
		entries: make([]cron.EntryID, 0),
	}
}
