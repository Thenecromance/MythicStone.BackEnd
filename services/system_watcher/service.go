// Package system_watcher implements system_watcher

package system_watcher

import (
	"MythicStone/Interface"
	"MythicStone/modules/storage"
	"MythicStone/modules/system/Events"
	"MythicStone/services/system_watcher/model"
	"context"
	"github.com/mackerelio/go-osstat/cpu"
	"github.com/mackerelio/go-osstat/loadavg"
	"github.com/mackerelio/go-osstat/memory"
	"time"
)

const ServiceVersion = "0.1.0"

// Service represents the system watcher service that monitors system resources.
type Service struct {
	running bool

	storage storage.Storage
	logger  Interface.Logger

	current *model.SystemStatus
	event   *Events.Module
}

// New creates and returns a new instance of the system watcher Service.
//
// Parameters:
//   - store: Storage interface for persisting system status data
//   - logger: Logger interface for service logging
//
// Returns:
//   - *Service: A new system watcher service instance
func New(store storage.Storage, logger Interface.Logger) *Service {
	return &Service{
		storage: store,
		logger:  logger,
		running: true,
		current: &model.SystemStatus{},
	}
}

// Init initializes the system watcher service.
// This method performs any necessary setup before the service starts running.
//
// Returns:
//   - error: Returns nil if initialization is successful, otherwise returns an error
func (s *Service) Init() error {

	return nil
}

// onStart is called when the service is starting and initiates the monitoring process.
// It starts a goroutine to continuously update system metrics.
//
// Parameters:
//   - ctx: Context for managing the service startup process with timeout
//
// Returns:
//   - error: Returns nil if startup is successful, otherwise returns an error
func (s *Service) onStart(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := s.Init(); err != nil {
		return err
	}

	go s.update()

	return nil
}

// onStop handles the service shutdown process.
// It performs any necessary cleanup when the service is stopping.
//
// Parameters:
//   - ctx: Context for managing the service shutdown process
//
// Returns:
//   - error: Returns nil if shutdown is successful, otherwise returns an error
func (s *Service) onStop(ctx context.Context) error {

	return nil
}

// update continuously collects system metrics at regular intervals.
// This method runs in a separate goroutine and updates CPU, memory, and load average information.
// It polls the system every 5 seconds while the service is running.
func (s *Service) update() {
	for s.running {
		s.current.TimeStamp = time.Now().Unix()

		mem, err := memory.Get()
		if err != nil {
			continue
		}
		s.current.Memory = &model.Memory{
			Total:     mem.Total,
			Used:      mem.Used,
			Cached:    mem.Cached,
			Free:      mem.Free,
			Active:    mem.Active,
			Inactive:  mem.Inactive,
			SwapTotal: mem.SwapTotal,
			SwapUsed:  mem.SwapUsed,
			SwapFree:  mem.SwapFree,
		}

		c, err := cpu.Get()
		if err != nil {
			continue
		}
		s.current.Cpu = &model.Cpu{
			User:   c.User,
			System: c.System,
			Idle:   c.Idle,
			Nice:   c.Nice,
			Total:  c.Total,
		}

		avg, err := loadavg.Get()
		if err != nil {
			continue
		}
		s.current.LoadAvg = &model.LoadAvg{
			Loadavg1:  avg.Loadavg1,
			Loadavg5:  avg.Loadavg5,
			Loadavg15: avg.Loadavg15,
		}

		time.Sleep(5 * time.Second) // 每5秒更新一次

		//s.event.Publish(context.Background(), Events.SystemStatusUpdate, s.current)
	}
}
