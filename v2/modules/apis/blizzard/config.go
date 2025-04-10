package blizzardModule

import "github.com/spf13/viper"

const tag = "api.blizzard."

func init() {
	setDefaultConfig()
}

func setDefaultConfig() {
	viper.SetDefault(tag+"client_id", "")
	viper.SetDefault(tag+"client_secret", "")
	viper.SetDefault(tag+"region", "us")
	viper.SetDefault(tag+"locale", "en_US")

	viper.SetDefault(tag+"auth_url", "https://oauth.battle.net/token")
}

func loadConfig() {

	viper.GetString(tag + "region")
	viper.GetString(tag + "locale")
}
