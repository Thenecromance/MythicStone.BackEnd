package mysqlModule

import (
	zapModule "MythicStone/v2/modules/system/zap"
	"context"
	"fmt"

	"github.com/spf13/viper"
	"go.uber.org/fx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func FxNew(lc fx.Lifecycle, logger *zapModule.Module) *gorm.DB {
	host := viper.GetString("mysql.host")
	port := viper.GetInt("mysql.port")
	user := viper.GetString("mysql.user")
	password := viper.GetString("mysql.password")
	dbname := viper.GetString("mysql.dbname")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, dbname)

	var err error
	dialector := mysql.New(mysql.Config{
		DSN: dsn, // data source name
	})
	cfg := &gorm.Config{
		CreateBatchSize: 1000,
	}
	client, err := gorm.Open(dialector, cfg)
	if err != nil {
		logger.SugaredLogger().Error(err)
		return nil
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.SugaredLogger().Info("MySQL module started")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.SugaredLogger().Info("MySQL module stopped")

			return nil
		},
	})
	return client
}
