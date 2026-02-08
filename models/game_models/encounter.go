package game_models

type Creature struct {
	Id              int    `json:"id"`
	Name            string `json:"name"`
	CreatureDisplay struct {
		Key struct {
			Href string `json:"href"`
		} `json:"key"`
		Id int `json:"id"`
	} `json:"creature_display"`
}

type Item struct {
	Id   int `json:"id"`
	Item struct {
		Key struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
		Id   int    `json:"id"`
	} `json:"item"`
}

type Encounter struct {
	Id          int        `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Creatures   []Creature `json:"creatures"`
	Items       []Item     `json:"items"`
	Sections    []struct {
		Id       int    `json:"id"`
		Title    string `json:"title"`
		BodyText string `json:"body_text,omitempty"`
		Sections []struct {
			Id       int    `json:"id"`
			Title    string `json:"title"`
			BodyText string `json:"body_text,omitempty"`
			Spell    struct {
				Key struct {
					Href string `json:"href"`
				} `json:"key"`
				Name string `json:"name"`
				Id   int    `json:"id"`
			} `json:"spell,omitempty"`
			Sections []struct {
				Id    int    `json:"id"`
				Title string `json:"title"`
				Spell struct {
					Key struct {
						Href string `json:"href"`
					} `json:"key"`
					Name string `json:"name"`
					Id   int    `json:"id"`
				} `json:"spell"`
			} `json:"sections,omitempty"`
			CreatureDisplay struct {
				Key struct {
					Href string `json:"href"`
				} `json:"key"`
				Id int `json:"id"`
			} `json:"creature_display,omitempty"`
		} `json:"sections,omitempty"`
		Spell struct {
			Key struct {
				Href string `json:"href"`
			} `json:"key"`
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"spell,omitempty"`
	} `json:"sections"`
	Instance struct {
		Key struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
		Id   int    `json:"id"`
	} `json:"instance"`
	Category struct {
		Type string `json:"type"`
	} `json:"category"`
	Modes []struct {
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"modes"`
}
