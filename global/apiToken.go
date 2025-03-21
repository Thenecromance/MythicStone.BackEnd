package global

type BlizzardToken struct {
	ClientID string `yaml:"client_id"`
	Token    string `yaml:"token"`
}

func defaultBlizzardToken() BlizzardToken {
	return BlizzardToken{
		ClientID: "Input your client id here",
		Token:    "Input your token here"}
}
