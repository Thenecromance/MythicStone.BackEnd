package mysqlModule

import (
	"MythicStone/Interface"
	"context"
	"time"

	"gorm.io/gorm/logger"
)

type gormLogger struct {
	l Interface.Logger
}

func (g *gormLogger) LogMode(level logger.LogLevel) logger.Interface {
	return g
}

func (g *gormLogger) Info(ctx context.Context, s string, i ...interface{}) {
	g.l.Infof(s, i...)
}

func (g *gormLogger) Warn(ctx context.Context, s string, i ...interface{}) {
	g.l.Warnf(s, i...)
}

func (g *gormLogger) Error(ctx context.Context, s string, i ...interface{}) {
	g.l.Errorf(s, i...)
}

func (g *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	sql, rowsAffected := fc()
	g.l.Debugf("SQL: %s, RowsAffected: %d, Error: %v", sql, rowsAffected, err)
}
