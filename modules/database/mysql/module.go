package mysqlModule

func init() {
	DefaultConfig()
}

type Module struct{}

/* type Module struct {
	log    *zap.SugaredLogger
	client *gorm.DB
}

func (m *Module) startup(ctx context.Context) error {
	m.log.Info("Starting MySQL module...")
	defer m.log.Info("MySQL module started")

	host := viper.GetString("mysql.host")
	port := viper.GetInt("mysql.port")
	user := viper.GetString("mysql.user")
	password := viper.GetString("mysql.password")
	dbname := viper.GetString("mysql.dbname")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, dbname)

	var err error
	dialector := mysql.New(mysql.Config{
		DSN: dsn, // data source name
		// DefaultStringSize:         global.Setting.SQL.DefaultStringSize,         // default size for string fields
		// DisableDatetimePrecision:  global.Setting.SQL.DisableDatetimePrecision,  // disable datetime precision, which not supported before MySQL 5.6
		// DontSupportRenameIndex:    global.Setting.SQL.DontSupportRenameIndex,    // drop & create when rename index, rename index not supported before MySQL 5.7, MariaDB
		// DontSupportRenameColumn:   global.Setting.SQL.DontSupportRenameColumn,   // `change` when rename column, rename column not supported before MySQL 8, MariaDB
		// SkipInitializeWithVersion: global.Setting.SQL.SkipInitializeWithVersion, // auto configure based on currently MySQL version
	})
	cfg := &gorm.Config{
		CreateBatchSize: 1000,
	}
	m.client, err = gorm.Open(dialector, cfg)

	return err
}

func (m *Module) stop(ctx context.Context) error {
	m.log.Info("MySQL module stopped")
	defer m.log.Info("MySQL module shutdown complete")
	return nil
}

func New(lc fx.Lifecycle, logger  Interface.LoggerModule) *Module {
	m := &Module{
		log: logger.SugaredLogger(),
	}
	lc.Append(fx.Hook{
		OnStart: m.startup,
		OnStop:  m.stop,
	})
	return m
}
*/
