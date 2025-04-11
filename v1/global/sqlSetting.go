package global

type sqlSetting struct {
	Username                  string `yaml:"username"`
	Password                  string `yaml:"password"`
	Host                      string `yaml:"host"`
	Port                      string `yaml:"port"`
	DbName                    string `yaml:"db_name"`
	DefaultStringSize         uint   `yaml:"default_string_size"`
	DisableDatetimePrecision  bool   `yaml:"disable_datetime_precision"`
	DontSupportRenameIndex    bool   `yaml:"dont_support_rename_index"`
	DontSupportRenameColumn   bool   `yaml:"dont_support_rename_column"`
	SkipInitializeWithVersion bool   `yaml:"skip_initialize_with_version"`
}

func defaultSqlSetting() sqlSetting {
	return sqlSetting{
		Username:                  "root",
		Password:                  "",
		Host:                      "localhost",
		Port:                      "3306",
		DbName:                    "mysql",
		DefaultStringSize:         256,
		DisableDatetimePrecision:  true,
		DontSupportRenameIndex:    true,
		DontSupportRenameColumn:   true,
		SkipInitializeWithVersion: false,
	}
}
