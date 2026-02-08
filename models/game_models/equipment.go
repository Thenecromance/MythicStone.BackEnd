package game_models

type Equipment struct {
	/*Character struct {
		ApiGroupName  string `json:"name"`
		Realm struct {
			ApiGroupName string `json:"name"`
			Slug string `json:"slug"`
		} `json:"realm"`
	} `json:"character"`*/

	EquippedItemSets []struct {
		DisplayString string `json:"display_string"`
		Effects       []struct {
			DisplayString string `json:"display_string"`
			IsActive      bool   `json:"is_active"`
			RequiredCount int    `json:"required_count"`
		} `json:"effects"`
		ItemSet struct {
			Name string `json:"name"`
		} `json:"item_set"`
		Items []struct {
			IsEquipped bool `json:"is_equipped"`
			Item       struct {
				Name string `json:"name"`
			} `json:"item"`
		} `json:"items"`
	} `json:"equipped_item_sets"`
	EquippedItems []struct {
		Armor struct {
			Display struct {
				Color *struct {
					A int `json:"a"`
					B int `json:"b"`
					G int `json:"g"`
					R int `json:"r"`
				} `json:"color"`
				DisplayString string `json:"display_string"`
			} `json:"display"`
			Value int `json:"value"`
		} `json:"armor"`
		ArtifactXp     int `json:"artifact_xp"`
		AzeriteDetails struct {
			Level struct {
				DisplayString string `json:"display_string"`
				Value         int    `json:"value"`
			} `json:"level"`
			PercentageToNextLevel int         `json:"percentage_to_next_level"`
			SelectedEssences      interface{} `json:"selected_essences"`
			SelectedPowers        interface{} `json:"selected_powers"`
			SelectedPowersString  string      `json:"selected_powers_string"`
		} `json:"azerite_details"`
		Binding struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"binding"`
		BonusList  []int `json:"bonus_list"`
		Context    int   `json:"context"`
		Durability struct {
			DisplayString string `json:"display_string"`
			Value         int    `json:"value"`
		} `json:"durability"`
		InventoryType struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"inventory_type"`
		ItemClass struct {
			Name string `json:"name"`
		} `json:"item_class"`
		ItemSubclass struct {
			Name string `json:"name"`
		} `json:"item_subclass"`
		Legacy string `json:"legacy"`
		Level  struct {
			DisplayString string `json:"display_string"`
			Value         int    `json:"value"`
		} `json:"level"`
		Media struct {
			Key struct {
				Href string `json:"href"`
			} `json:"Key"`
			Icon string `json:"icon"`
			Id   int    `json:"id"`
		} `json:"media"`
		ModifiedAppearanceId int    `json:"modified_appearance_id,omitempty"`
		Name                 string `json:"name"`
		NameDescription      struct {
			Color *struct {
				A int `json:"a"`
				B int `json:"b"`
				G int `json:"g"`
				R int `json:"r"`
			} `json:"color"`
			DisplayString string `json:"display_string"`
		} `json:"name_description"`
		Quality struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"quality"`
		Quantity     int `json:"quantity"`
		Requirements struct {
			Level struct {
				DisplayString string `json:"display_string"`
				Value         int    `json:"value"`
			} `json:"level"`
			PlayableClasses struct {
				DisplayString string `json:"display_string"`
				Links         []struct {
					Name string `json:"name"`
				} `json:"links"`
			} `json:"playable_classes"`
			PlayableSpecializations interface{} `json:"playable_specializations"`
		} `json:"requirements"`
		SellPrice struct {
			DisplayStrings struct {
				Copper string `json:"copper"`
				Gold   string `json:"gold"`
				Header string `json:"header"`
				Silver string `json:"silver"`
			} `json:"display_strings"`
			Value int `json:"value"`
		} `json:"sell_price"`
		Set struct {
			DisplayString string `json:"display_string"`
			Effects       []struct {
				DisplayString string `json:"display_string"`
				IsActive      bool   `json:"is_active"`
				RequiredCount int    `json:"required_count"`
			} `json:"effects"`
			ItemSet struct {
				Name string `json:"name"`
			} `json:"item_set"`
			Items []struct {
				IsEquipped bool `json:"is_equipped"`
				Item       struct {
					Name string `json:"name"`
				} `json:"item"`
			} `json:"items"`
		} `json:"set"`
		Slot struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"slot"`
		Stats []struct {
			Display struct {
				Color struct {
					A int `json:"a"`
					B int `json:"b"`
					G int `json:"g"`
					R int `json:"r"`
				} `json:"color"`
				DisplayString string `json:"display_string"`
			} `json:"display"`
			Type struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"type"`
			Value        int  `json:"value"`
			IsNegated    bool `json:"is_negated,omitempty"`
			IsEquipBonus bool `json:"is_equip_bonus,omitempty"`
		} `json:"stats"`
		Transmog struct {
			DisplayString string `json:"display_string"`
			Item          struct {
				Id  int `json:"id"`
				Key struct {
				} `json:"key"`
				Name string `json:"name"`
			} `json:"item"`
			ItemModifiedAppearanceId int `json:"item_modified_appearance_id"`
		} `json:"transmog"`
		Weapon struct {
			AttackSpeed struct {
				DisplayString string `json:"display_string"`
				Value         int    `json:"value"`
			} `json:"attack_speed"`
			Damage struct {
				DamageClass struct {
					Name string `json:"name"`
					Type string `json:"type"`
				} `json:"damage_class"`
				DisplayString string `json:"display_string"`
				MaxValue      int    `json:"max_value"`
				MinValue      int    `json:"min_value"`
			} `json:"damage"`
			Dps struct {
				DisplayString string  `json:"display_string"`
				Value         float64 `json:"value"`
			} `json:"dps"`
		} `json:"weapon"`
		IsSubclassHidden     bool `json:"is_subclass_hidden,omitempty"`
		ModifiedCraftingStat []struct {
			Id   int    `json:"id"`
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"modified_crafting_stat,omitempty"`
		Sockets []struct {
			DisplayString string `json:"display_string"`
			Item          struct {
				Name string `json:"name"`
			} `json:"item"`
			Media struct {
				Icon string `json:"icon"`
				Id   int    `json:"id"`
			} `json:"media"`
			SocketType struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"socket_type"`
		} `json:"sockets,omitempty"`
		Enchantments []struct {
			DisplayString   string `json:"display_string"`
			EnchantmentId   int    `json:"enchantment_id"`
			EnchantmentSlot struct {
				Id   int    `json:"id"`
				Type string `json:"type"`
			} `json:"enchantment_slot"`
			SourceItem struct {
				Id  int `json:"id"`
				Key struct {
				} `json:"key"`
				Name string `json:"name"`
			} `json:"source_item"`
			Spell struct {
				Description string `json:"description"`
				Spell       struct {
					Name string `json:"name"`
				} `json:"spell"`
			} `json:"spell"`
		} `json:"enchantments,omitempty"`
		Description    string `json:"description,omitempty"`
		UniqueEquipped string `json:"unique_equipped,omitempty"`
		Spells         []struct {
			Description string `json:"description"`
			Spell       struct {
				Name string `json:"name"`
			} `json:"spell"`
		} `json:"spells,omitempty"`
		LimitCategory string `json:"limit_category,omitempty"`
	} `json:"equipped_items"`
}
