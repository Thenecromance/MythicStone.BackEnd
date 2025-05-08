package mysqlModule

import (
	zapModule "MythicStone/v2/modules/system/zap"
	"context"
	"fmt"
	"go.uber.org/zap"
	"gorm.io/gorm/logger"
	"time"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type gormLogger struct {
	l *zap.SugaredLogger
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

func FxNew( /*lc fx.Lifecycle,*/ logger *zapModule.Module) *gorm.DB {
	host := viper.GetString("db.mysql.host")
	port := viper.GetInt("db.mysql.port")
	user := viper.GetString("db.mysql.user")
	password := viper.GetString("db.mysql.password")
	dbname := viper.GetString("db.mysql.dbname")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, dbname)
	logger.SugaredLogger().Named("sql").Infof("MySQL DSN: %s", dsn)
	var err error
	dia := mysql.New(mysql.Config{
		DSN: dsn, // data source name
	})
	cfg := &gorm.Config{
		CreateBatchSize: 1000,
	}
	client, err := gorm.Open(dia, cfg)

	if err != nil {
		logger.SugaredLogger().Error(err)
		return nil
	}
	/*	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.SugaredLogger().Info("MySQL module started")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.SugaredLogger().Info("MySQL module stopped")

			return nil
		},
	})*/
	client.Logger = &gormLogger{
		l: logger.SugaredLogger().Named("sql"),
	}
	return client
}
