package gameModel

/*
An Official API response for the Specialization endpoint
*/

type Specialization struct {
	Specializations      []*SpecializationItem `json:"specializations"`
	ActiveSpecialization struct {
		Name string `json:"name"`
		Id   int    `json:"id"`
	} `json:"active_specialization"`
	Character struct {
		Name  string `json:"name"`
		Id    int    `json:"id"`
		Realm struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
			Slug string `json:"slug"`
		} `json:"realm"`
	} `json:"character"`
	ActiveHeroTalentTree struct {
		Name string `json:"name"`
		Id   int    `json:"id"`
	} `json:"active_hero_talent_tree"`
}

type SpecializationItem struct {
	Loadouts       []*Loadout       `json:"loadouts"`
	PvpTalentSlots []*PvpTalentSlot `json:"pvp_talent_slots"`
	Specialization struct {
		Name string `json:"name"`
		Id   int    `json:"id"`
	} `json:"specialization"`
}

type Loadout struct {
	IsActive                bool                   `json:"is_active"`
	TalentLoadoutCode       string                 `json:"talent_loadout_code"`

	SelectedClassTalents    []*SelectedClassTalent `json:"selected_class_talents"`
	SelectedSpecTalents     []*SelectedSpecTalent  `json:"selected_spec_talents"`
	SelectedHeroTalents     []*SelectedHeroTalent  `json:"selected_hero_talents,omitempty"`

	SelectedClassTalentTree struct {
		Name string `json:"name"`
	} `json:"selected_class_talent_tree"`
	SelectedSpecTalentTree struct {
		Name string `json:"name"`
	} `json:"selected_spec_talent_tree"`
	SelectedHeroTalentTree struct {
		Name string `json:"name"`
		Id   int    `json:"id"`
	} `json:"selected_hero_talent_tree,omitempty"`
}

type PvpTalentSlot struct {
	Selected struct {
		Talent struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"talent"`
		SpellTooltip struct {
			Spell struct {
				Name string `json:"name"`
				Id   int    `json:"id"`
			} `json:"spell"`
			Description string `json:"description"`
			CastTime    string `json:"cast_time"`
			PowerCost   string `json:"power_cost,omitempty"`
			Range       string `json:"range,omitempty"`
			Cooldown    string `json:"cooldown,omitempty"`
		} `json:"spell_tooltip"`
	} `json:"selected"`
	SlotNumber int `json:"slot_number"`
}

type SelectedClassTalent struct {
	Id      int `json:"id"`
	Rank    int `json:"rank"`
	Tooltip struct {
		Talent struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"talent"`
		SpellTooltip struct {
			Spell struct {
				Name string `json:"name"`
				Id   int    `json:"id"`
			} `json:"spell"`
			Description string `json:"description"`
			CastTime    string `json:"cast_time"`
			Range       string `json:"range,omitempty"`
			Cooldown    string `json:"cooldown,omitempty"`
			PowerCost   string `json:"power_cost,omitempty"`
		} `json:"spell_tooltip"`
	} `json:"tooltip,omitempty"`
	DefaultPoints int `json:"default_points,omitempty"`
}

type SelectedSpecTalent struct {
	Id      int `json:"id"`
	Rank    int `json:"rank"`
	Tooltip struct {
		Talent struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"talent"`
		SpellTooltip struct {
			Spell struct {
				Name string `json:"name"`
				Id   int    `json:"id"`
			} `json:"spell"`
			Description string `json:"description"`
			CastTime    string `json:"cast_time"`
			Cooldown    string `json:"cooldown,omitempty"`
			PowerCost   string `json:"power_cost,omitempty"`
			Range       string `json:"range,omitempty"`
		} `json:"spell_tooltip"`
	} `json:"tooltip"`
}

type SelectedHeroTalent struct {
	Id      int `json:"id"`
	Rank    int `json:"rank"`
	Tooltip struct {
		Talent struct {
			Name string `json:"name"`
			Id   int    `json:"id"`
		} `json:"talent"`
		SpellTooltip struct {
			Spell struct {
				Name string `json:"name"`
				Id   int    `json:"id"`
			} `json:"spell"`
			Description string `json:"description"`
			CastTime    string `json:"cast_time"`
		} `json:"spell_tooltip"`
	} `json:"tooltip"`
	DefaultPoints int `json:"default_points,omitempty"`
}
