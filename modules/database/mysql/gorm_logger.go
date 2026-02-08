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
	g.l.Warnf(s, i...)
}

func (g *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	/*
		sql, _ := fc()
		now := time.Now()
		since := now.Sub(begin)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			g.l.Errorf("SQL:\n %s cost : %d ms err: %v", sql, since.Milliseconds(), err)
			return
		} else {
			g.l.Debugf("SQL:\n %s cost : %d ms ", sql, since.Milliseconds())
		}*/
}
