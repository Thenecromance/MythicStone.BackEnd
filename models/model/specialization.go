package model

type Specialization struct {
	ActiveHeroTalentTree `json:"active_hero_talent_tree" gorm:"serializer:json"`
	ActiveSpecialization struct {
		Icon string `json:"icon"`
		Id   int    `json:"id"`
		Key  struct {
			Href string `json:"href"`
		} `json:"key"`
		Name string `json:"name"`
	} `json:"active_specialization" gorm:"serializer:json"`
	Specializations []struct {
		Loadouts []struct {
			IsActive                bool `json:"is_active"`
			SelectedClassTalentTree struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
				Key  struct {
				} `json:"key"`
				Name string `json:"name"`
			} `json:"selected_class_talent_tree"`
			SelectedClassTalents []struct {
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
						PowerCost string `json:"power_cost,omitempty"`
						Range     string `json:"range,omitempty"`
						Cooldown  string `json:"cooldown,omitempty"`
					} `json:"spell_tooltip"`
					Talent struct {
						Id  int `json:"id"`
						Key struct {
						} `json:"key"`
						Name string `json:"name"`
					} `json:"talent"`
				} `json:"tooltip"`
				DefaultPoints int `json:"default_points,omitempty"`
			} `json:"selected_class_talents"`
			SelectedHeroTalentTree struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
				Key  struct {
					Href string `json:"href"`
				} `json:"key"`
				Name string `json:"name"`
			} `json:"selected_hero_talent_tree"`
			SelectedHeroTalents []struct {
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
			} `json:"selected_hero_talents"`
			SelectedSpecTalentTree struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
				Key  struct {
					Href string `json:"href"`
				} `json:"key"`
				Name string `json:"name"`
			} `json:"selected_spec_talent_tree"`
			SelectedSpecTalents []struct {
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
						PowerCost string `json:"power_cost,omitempty"`
						Cooldown  string `json:"cooldown,omitempty"`
						Range     string `json:"range,omitempty"`
					} `json:"spell_tooltip"`
					Talent struct {
						Id  int `json:"id"`
						Key struct {
						} `json:"key"`
						Name string `json:"name"`
					} `json:"talent"`
				} `json:"tooltip"`
			} `json:"selected_spec_talents"`
			TalentLoadoutCode string `json:"talent_loadout_code"`
		} `json:"loadouts"`
		PvpTalentSlots []struct {
			Selected struct {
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
					Cooldown string `json:"cooldown,omitempty"`
				} `json:"spell_tooltip"`
				Talent struct {
					Id  int `json:"id"`
					Key struct {
					} `json:"key"`
					Name string `json:"name"`
				} `json:"talent"`
			} `json:"selected"`
			SlotNumber int `json:"slot_number"`
		} `json:"pvp_talent_slots"`
		Specialization struct {
			Icon string `json:"icon"`
			Id   int    `json:"id"`
			Key  struct {
				Href string `json:"href"`
			} `json:"key"`
			Name string `json:"name"`
		} `json:"specialization"`
	} `json:"specializations" gorm:"serializer:json"`
}

type ActiveHeroTalentTree struct {
	Icon string `json:"icon"`
	Id   int    `json:"id"`
	Key  struct {
		Href string `json:"href"`
	} `json:"key"`
	Name string `json:"name"`
}
