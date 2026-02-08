package game_models

type Statistics struct {
	Agility struct {
		Base      int `json:"base"`
		Effective int `json:"effective"`
	} `json:"agility"`
	Armor struct {
		Base      int `json:"base"`
		Effective int `json:"effective"`
	} `json:"armor"`
	AttackPower int `json:"attack_power"`
	Avoidance   struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
	} `json:"avoidance"`
	Block struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"block"`
	BonusArmor int `json:"bonus_armor"`
	Dodge      struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"dodge"`
	Health    int `json:"health"`
	Intellect struct {
		Base      int `json:"base"`
		Effective int `json:"effective"`
	} `json:"intellect"`
	LifeSteal struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"lifesteal"`
	MainHandDamageMax float64 `json:"main_hand_damage_max"`
	MainHandDamageMin float64 `json:"main_hand_damage_min"`
	MainHandDps       float64 `json:"main_hand_dps"`
	MainHandSpeed     float64 `json:"main_hand_speed"`
	ManaRegen         int     `json:"mana_regen"`
	ManaRegenCombat   int     `json:"mana_regen_combat"`
	Mastery           struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"mastery"`
	MeleeCrit struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"melee_crit"`
	MeleeHaste struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"melee_haste"`
	OffHandDamageMax float64 `json:"off_hand_damage_max"`
	OffHandDamageMin float64 `json:"off_hand_damage_min"`
	OffHandDps       float64 `json:"off_hand_dps"`
	OffHandSpeed     float64 `json:"off_hand_speed"`
	Parry            struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"parry"`
	Power     int `json:"power"`
	PowerType struct {
		Name string `json:"name"`
	} `json:"power_type"`
	RangedCrit struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"ranged_crit"`
	RangedHaste struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"ranged_haste"`
	Speed struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
	} `json:"speed"`
	SpellCrit struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"spell_crit"`
	SpellHaste struct {
		RatingBonus      float64 `json:"rating_bonus"`
		RatingNormalized int     `json:"rating_normalized"`
		Value            float64 `json:"value"`
	} `json:"spell_haste"`
	SpellPenetration int `json:"spell_penetration"`
	SpellPower       int `json:"spell_power"`
	Stamina          struct {
		Base      int `json:"base"`
		Effective int `json:"effective"`
	} `json:"stamina"`
	Strength struct {
		Base      int `json:"base"`
		Effective int `json:"effective"`
	} `json:"strength"`
	Versatility                 int     `json:"versatility"`
	VersatilityDamageDoneBonus  float64 `json:"versatility_damage_done_bonus"`
	VersatilityDamageTakenBonus float64 `json:"versatility_damage_taken_bonus"`
	VersatilityHealingDoneBonus float64 `json:"versatility_healing_done_bonus"`
}
