package zapModule

import (
	"go.uber.org/zap"
)

// initialize sets up the logger configuration and initializes the logger instances.
func (m *Module) initialize() error {

	m.logger, _ = zap.NewDevelopment()
	m.sugar = m.logger.Sugar()

	return nil
}
