package global

type redisSetting struct {
	Addr       string `yaml:"addr"`
	PassWord   string `yaml:"password"`
	DB         int    `yaml:"db"`
	MaxRetries int    `yaml:"max_retries"`
}

func defaultRedisSetting() redisSetting {
	return redisSetting{
		Addr:       "localhost:6379",
		PassWord:   "",
		DB:         0,
		MaxRetries: 3,
	}
}
