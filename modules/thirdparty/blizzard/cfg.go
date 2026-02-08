package blizzardModule

import "github.com/spf13/viper"

func DefaultConfig() {
	viper.SetDefault(tag+".auth_url", "https://us.battle.net/oauth/token")
	viper.SetDefault(tag+".client_id", "")
	viper.SetDefault(tag+".client_secret", "")
	viper.SetDefault(tag+".region", "us")
	viper.SetDefault(tag+".locale", "en_US")
}
