package gameModel

type ResponseCN struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    SpecializationsCN `json:"data"`
}
type SpecializationsCN struct {
	Specializations      []*SpecializationItemCN `json:"specializations"`
	ActiveSpecialization struct {
		Icon string `json:"icon"`
		Id   int    `json:"id"`
		Key  struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
	} `json:"active_specialization"`
	// missing Character struct
	ActiveHeroTalentTree struct {
		Icon string `json:"icon"`
		Id   int    `json:"id"`
		Key  struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
	} `json:"active_hero_talent_tree"`
}

type SpecializationItemCN struct {
	Loadouts       []*LoadoutCN       `json:"loadouts"`
	PvpTalentSlots []*PvpTalentSlotCN `json:"pvp_talent_slots"`
	Specialization struct {
		Icon string `json:"icon"`
		Id   int    `json:"id"`
		Key  struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
	} `json:"specialization"`
}

type LoadoutCN struct {
	IsActive          bool   `json:"is_active"`
	TalentLoadoutCode string `json:"talent_loadout_code"`

	SelectedClassTalents []*SelectedClassTalent  `json:"selected_class_talents"`
	SelectedSpecTalents  []*SelectedSpecTalentCN `json:"selected_spec_talents"`
	SelectedHeroTalents  []*SelectedHeroTalentCN `json:"selected_hero_talents"`

	SelectedClassTalentTree struct {
		Icon string `json:"icon"`
		Id   int    `json:"id"`
		Key  struct {
		} `json:"key"`
		Name string `json:"name"`
	} `json:"selected_class_talent_tree"`
	SelectedSpecTalentTree struct {
		Icon string `json:"icon"`
		Id   int    `json:"id"`
		Key  struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
	} `json:"selected_spec_talent_tree"`
	SelectedHeroTalentTree struct {
		Icon string `json:"icon"`
		Id   int    `json:"id"`
		Key  struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
	} `json:"selected_hero_talent_tree"`
}

type PvpTalentSlotCN struct {
	Selected struct {
		SpellTooltip struct {
			CastTime    string `json:"cast_time"`
			Cooldown    string `json:"cooldown,omitempty"`
			Description string `json:"description"`
			Spell       struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
				Key  struct {
					Href string `json:"href"`
				} `json:"key"`
				Name string `json:"name"`
			} `json:"spell"`
		} `json:"spell_tooltip"`
		Talent struct {
			Id  int `json:"id"`
			Key struct {
			} `json:"key"`
			Name string `json:"name"`
		} `json:"talent"`
	} `json:"selected"`
	SlotNumber int `json:"slot_number"`
}

type SelectedClassTalentCN struct {
	Id      int `json:"id"`
	Rank    int `json:"rank"`
	Tooltip struct {
		SpellTooltip struct {
			CastTime    string `json:"cast_time"`
			Description string `json:"description"`
			Spell       struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
				Key  struct {
					Href string `json:"href"`
				} `json:"key"`
				Name string `json:"name"`
			} `json:"spell"`
			Cooldown  string `json:"cooldown,omitempty"`
			Range     string `json:"range,omitempty"`
			PowerCost string `json:"power_cost,omitempty"`
		} `json:"spell_tooltip"`
		Talent struct {
			Id  int `json:"id"`
			Key struct {
			} `json:"key"`
			Name string `json:"name"`
		} `json:"talent"`
	} `json:"tooltip"`
	DefaultPoints int `json:"default_points,omitempty"`
}

type SelectedSpecTalentCN struct {
	Id      int `json:"id"`
	Rank    int `json:"rank"`
	Tooltip struct {
		SpellTooltip struct {
			CastTime    string `json:"cast_time"`
			Description string `json:"description"`
			Spell       struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
				Key  struct {
					Href string `json:"href"`
				} `json:"key"`
				Name string `json:"name"`
			} `json:"spell"`
			Cooldown  string `json:"cooldown,omitempty"`
			PowerCost string `json:"power_cost,omitempty"`
			Range     string `json:"range,omitempty"`
		} `json:"spell_tooltip"`
		Talent struct {
			Id  int `json:"id"`
			Key struct {
			} `json:"key"`
			Name string `json:"name"`
		} `json:"talent"`
	} `json:"tooltip"`
}

type SelectedHeroTalentCN struct {
	DefaultPoints int `json:"default_points,omitempty"`
	Id            int `json:"id"`
	Rank          int `json:"rank"`
	Tooltip       struct {
		SpellTooltip struct {
			CastTime    string `json:"cast_time"`
			Description string `json:"description"`
			Spell       struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
				Key  struct {
					Href string `json:"href"`
				} `json:"key"`
				Name string `json:"name"`
			} `json:"spell"`
		} `json:"spell_tooltip"`
		Talent struct {
			Id  int `json:"id"`
			Key struct {
			} `json:"key"`
			Name string `json:"name"`
		} `json:"talent"`
	} `json:"tooltip"`
}
