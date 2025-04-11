package global

type WarCraftLogToken struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
}

func defaultWarCraftLogToken() WarCraftLogToken {
	return WarCraftLogToken{
		ClientID:     "Input your warcraft log client id here",
		ClientSecret: "Input your warcraft log client secret here",
	}
}
