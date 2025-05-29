//go:build gin
// +build gin

package system_watcher

import (
	"MythicStone/services/system_watcher/model"
)

func (s *Service) getSystemStatus() (*model.SystemStatus, error) {
	return s.current, nil
}
