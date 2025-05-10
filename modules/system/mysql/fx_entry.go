package mysqlModule

import (
	"MythicStone/Interface"
	"MythicStone/global"
	"fmt"

	"go.uber.org/fx"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew( /*lc fx.Lifecycle,*/ logger Interface.LoggerModule) *gorm.DB {
	host := viper.GetString("db.mysql.host")
	port := viper.GetInt("db.mysql.port")
	user := viper.GetString("db.mysql.user")
	password := viper.GetString("db.mysql.password")
	dbname := viper.GetString("db.mysql.dbname")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, dbname)
	logger.GetLoggerByName("sql").Debugf("MySQL DSN: %s", dsn)
	var err error
	dia := mysql.New(mysql.Config{
		DSN: dsn, // data source name
	})
	cfg := &gorm.Config{
		CreateBatchSize: 1000,
	}
	client, err := gorm.Open(dia, cfg)

	if err != nil {
		logger.GetLogger().Error(err)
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
		l: logger.GetLoggerByName("sql"),
	}
	return client
}
