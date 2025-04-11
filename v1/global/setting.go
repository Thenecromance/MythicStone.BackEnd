package global

import (
	logConfig "MythicStone/v1/utils/log/config"
)

var (
	Setting Settings
)

type Settings struct {
	SQL             sqlSetting                `yaml:"sql"`
	Redis           redisSetting              `yaml:"redis"`
	Token           BlizzardToken             `yaml:"blizzard"`
	WCLToken        WarCraftLogToken          `yaml:"wcl"`
	CurseForgeToken string                    `yaml:"curseforge"`
	Log             logConfig.CustomZapConfig `yaml:"log"`
}

func DefaultSetting() Settings {
	return Settings{
		Redis:           defaultRedisSetting(),
		SQL:             defaultSqlSetting(),
		Token:           defaultBlizzardToken(),
		Log:             logConfig.DefaultZapConfig(),
		CurseForgeToken: "",
	}
}
