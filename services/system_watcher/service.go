// Package system_watcher implements system_watcher

package system_watcher

import (
	"MythicStone/Interface"
	"MythicStone/modules/storage"
	"MythicStone/services/system_watcher/model"
	"context"
	"github.com/mackerelio/go-osstat/cpu"
	"github.com/mackerelio/go-osstat/loadavg"
	"github.com/mackerelio/go-osstat/memory"
	"time"
)

const ServiceVersion = "0.1.0"

// Service 核心服务结构
type Service struct {
	// 添加服务依赖字段
	running bool

	storage storage.Storage
	logger  Interface.Logger

	current *model.SystemStatus
}

// New 创建服务实例
func New(store storage.Storage, logger Interface.Logger) *Service {
	return &Service{
		storage: store,
		logger:  logger,
		running: true,
		current: &model.SystemStatus{},
	}
}

// Init 初始化服务
func (s *Service) Init() error {
	// 初始化逻辑
	return nil
}

// onStart 服务启动逻辑
func (s *Service) onStart(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// 启动逻辑
	if err := s.Init(); err != nil {
		return err
	}

	go s.update()

	return nil
}

// onStop 服务停止逻辑
func (s *Service) onStop(ctx context.Context) error {
	// 清理逻辑
	return nil
}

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
	}
}
