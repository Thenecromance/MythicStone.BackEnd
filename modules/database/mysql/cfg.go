package mysqlModule

import "github.com/spf13/viper"

func DefaultConfig() {
	viper.SetDefault("db.mysql.host", "localhost")
	viper.SetDefault("db.mysql.port", 3306)
	viper.SetDefault("db.mysql.user", "root")
	viper.SetDefault("db.mysql.password", "")
	viper.SetDefault("db.mysql.dbname", "test")
}
