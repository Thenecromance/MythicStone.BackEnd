package game_models

type CharacterSummary struct {
	Name   string `json:"name"`
	Gender struct {
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"gender"`
	Faction struct {
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"faction"`
	Race struct {
		Name string `json:"name"`
	} `json:"race"`
	CharacterClass struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
	} `json:"character_class"`
	ActiveSpec struct {
		Name string `json:"name"`
	} `json:"active_spec"`
	Realm struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"realm"`
	Guild struct {
		Name  string `json:"name"`
		Realm struct {
			Name string `json:"name"`
			Slug string `json:"slug"`
		} `json:"realm"`
		Faction struct {
			Type string `json:"type"`
			Name string `json:"name"`
		} `json:"faction"`
	} `json:"guild"`
	Level              int   `json:"level"`
	Experience         int   `json:"experience"`
	AchievementPoints  int   `json:"achievement_points"`
	LastLoginTimestamp int64 `json:"last_login_timestamp"`
	AverageItemLevel   int   `json:"average_item_level"`
	EquippedItemLevel  int   `json:"equipped_item_level"`
	ActiveTitle        struct {
		Name          string `json:"name"`
		DisplayString string `json:"display_string"`
	} `json:"active_title"`
	NameSearch string `json:"name_search"`
}

type Summary struct {
	CharacterSummary CharacterSummary `json:"character_summary"`
	Token            string           `json:"token"`
	Allow            bool             `json:"allow"`
}
