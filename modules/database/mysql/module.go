package mysqlModule

import (
	"MythicStone/modules/storage/database"
	"MythicStone/modules/system/logger"
	"context"
	"fmt"
	"time"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	DefaultConfig()
}

type Module struct {
	db *gorm.DB
}

// BatchDelete implements Persistence.
func (m *Module) BatchDelete(ctx context.Context, keys ...string) error {
	panic("unimplemented")
}

// BatchGet implements Persistence.
func (m *Module) BatchGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	panic("unimplemented")
}

// BatchSet implements Persistence.
func (m *Module) BatchSet(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	panic("unimplemented")
}

// Delete implements Persistence.
func (m *Module) Delete(ctx context.Context, target any) error {
	panic("unimplemented")
}

// Exists implements Persistence.
func (m *Module) Exists(ctx context.Context, target any) (bool, error) {
	panic("unimplemented")
}

// Get implements Persistence.
func (m *Module) Get(ctx context.Context, out any) error {
	panic("unimplemented")
}

// Migrate implements Persistence.
func (m *Module) Migrate(obj interface{}) error {
	panic("unimplemented")
}

// Save implements Persistence.
func (m *Module) Save(ctx context.Context, value any) error {
	panic("unimplemented")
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
	}
	client, err := gorm.Open(dia, cfg)
	if err != nil {
		logger.GetLogger().Error(err)
		return nil
	}

	client.Logger = &gormLogger{
		l: logger.GetLoggerByName("sql"),
	}
	m.db = client

	return m

}
