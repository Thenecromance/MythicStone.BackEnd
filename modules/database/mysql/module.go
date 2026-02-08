package mysqlModule

import (
	"MythicStone/modules/database"
	"MythicStone/modules/system/logger"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
	DefaultConfig()
}

type Module struct {
	db *gorm.DB
}

// BatchDelete implements Persistence.
func (m *Module) BatchDelete(ctx context.Context, keys ...string) error {
	return errors.New("batch delete is not implemented")
}

// BatchGet implements Persistence.
func (m *Module) BatchGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	return nil, errors.New("batch get is not implemented")
}

// BatchSet implements Persistence.
func (m *Module) BatchSet(ctx context.Context, items []interface{}) error {
	logger.GetLoggerByName("sql").Debugf("BatchSet items: %d", len(items))
	return m.db.WithContext(ctx).CreateInBatches(
		items, 1000).Error
}

// Delete implements Persistence.
func (m *Module) Delete(ctx context.Context, target any) error {
	return m.db.WithContext(ctx).Delete(target).Error
}

// Exists implements Persistence.
func (m *Module) Exists(ctx context.Context, target any) (bool, error) {
	/* if m.db.Find(target).RowsAffected == 0 {
		return false, nil
	}
	return true, nil */
	result := m.db.WithContext(ctx).First(target)
	err := result.Error
	return errors.Is(err, gorm.ErrRecordNotFound), nil

}

// Get implements Persistence.
func (m *Module) Get(ctx context.Context, out any) error {
	return m.db.WithContext(ctx).First(out, out).Error
}

// Migrate implements Persistence.
func (m *Module) Migrate(obj interface{}) error {
	return m.db.AutoMigrate(obj)
}

// Save implements Persistence.
func (m *Module) Save(ctx context.Context, value any) error {
	m.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Save(value)

	return nil
}

func (m *Module) GetDB() *gorm.DB {
	return m.db
}

func New() database.Persistence {
	m := &Module{}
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
		PrepareStmt:     true,
		TranslateError:  true,
	}
	client, err := gorm.Open(dia, cfg)

	if err != nil {
		logger.GetLogger().Error(err)
		return nil
	}
	sqlDB, _ := client.DB()
	sqlDB.SetMaxIdleConns(200)  // 根据实际负载调整
	sqlDB.SetMaxOpenConns(1000) // 略高于最大QPS预期
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)
	client.Logger = &gormLogger{
		l: logger.GetLoggerByName("sql"),
	}
	m.db = client

	return m

}
