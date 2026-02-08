package game_models

type DungeonSeason struct {
	BestRuns []struct {
		CompletedTimestamp int64 `json:"completed_timestamp"`
		Dungeon            struct {
			// Icon string `json:"icon"`
			Id int `json:"id"`
			/* Key  struct {
				Href string `json:"href"`
			} `json:"key"` */
			Name string `json:"name"`
		} `json:"dungeon"`
		Duration              int  `json:"duration"`
		IsCompletedWithinTime bool `json:"is_completed_within_time"`
		KeystoneAffixes       []struct {
			Id int `json:"id"`
			/* 	Key struct {
				Href string `json:"href"`
			} `json:"key"` */
			Name string `json:"name"`
		} `json:"keystone_affixes"`
		KeystoneLevel int `json:"keystone_level"`
		MapRating     struct {
			Color struct {
				A int `json:"a"`
				B int `json:"b"`
				G int `json:"g"`
				R int `json:"r"`
			} `json:"color"`
			Rating float64 `json:"rating"`
		} `json:"map_rating"` // this map's best rating
		MythicRating struct {
			Color struct {
				A int `json:"a"`
				B int `json:"b"`
				G int `json:"g"`
				R int `json:"r"`
			} `json:"color"`
			Rating float64 `json:"rating"`
		} `json:"mythic_rating"` // this run's rating
		Members []struct {
			Character struct {
				ClassId int    `json:"class_id"`
				Id      int    `json:"id"`
				Name    string `json:"name"`
				Realm   struct {
					Id   int    `json:"id"`
					Slug string `json:"slug"`
				} `json:"realm"`
			} `json:"character"`
			EquippedItemLevel int `json:"equipped_item_level"`
			Race              struct {
				Id   int    `json:"id"`
				Name string `json:"name"`
			} `json:"race"`
			Specialization struct {
				Id   int    `json:"id"`
				Name string `json:"name"`
			} `json:"specialization"`
		} `json:"members"`
	} `json:"best_runs"` // this run's rating

	MythicRating struct {
		Color struct {
			A int `json:"a"`
			B int `json:"b"`
			G int `json:"g"`
			R int `json:"r"`
		} `json:"color"`
		Rating float64 `json:"rating"`
	} `json:"mythic_rating"`
	// Character struct {
	// 	Id  int `json:"id"`
	// 	Key struct {
	// 		Href string `json:"href"`
	// 	} `json:"key"`
	// 	ApiGroupName string `json:"name"`
	// 	Realm        struct {
	// 		Id  int `json:"id"`
	// 		Key struct {
	// 			Href string `json:"href"`
	// 		} `json:"key"`
	// 		ApiGroupName string `json:"name"`
	// 		Slug         string `json:"slug"`
	// 	} `json:"realm"`
	// } `json:"character"`
	/*Season struct {
		Key struct {
			Href string `json:"href"`
		} `json:"Key"`
		Id        int    `json:"id"`
		SeasonStr string `json:"season_str"`
	} `json:"season"`*/
}

func (b *DungeonSeason) Rating() float32 {

	return float32(b.MythicRating.Rating)
}

type PeriodDungeon struct {
	/*Character struct {
		ApiGroupName  string `json:"name"`
		Realm struct {
			ApiGroupName string `json:"name"`
			Slug string `json:"slug"`
		} `json:"realm"`
	} `json:"character"`*/
	CurrentMythicRating struct {
		Color struct {
			A int `json:"a"`
			B int `json:"b"`
			G int `json:"g"`
			R int `json:"r"`
		} `json:"color"`
		Rating float64 `json:"rating"`
	} `json:"current_mythic_rating"`
	CurrentPeriod struct {
		BestRuns []struct {
			CompletedTimestamp int64 `json:"completed_timestamp"`
			Dungeon            struct {
				Name string `json:"name"`
			} `json:"dungeon"`
			Duration              int  `json:"duration"`
			IsCompletedWithinTime bool `json:"is_completed_within_time"`
			KeystoneAffixes       []struct {
				Name string `json:"name"`
			} `json:"keystone_affixes"`
			KeystoneLevel int `json:"keystone_level"`
			MapRating     struct {
				Color struct {
					A int `json:"a"`
					B int `json:"b"`
					G int `json:"g"`
					R int `json:"r"`
				} `json:"color"`
				Rating float64 `json:"rating"`
			} `json:"map_rating"`
			MythicRating struct {
				Color struct {
					A int `json:"a"`
					B int `json:"b"`
					G int `json:"g"`
					R int `json:"r"`
				} `json:"color"`
				Rating float64 `json:"rating"`
			} `json:"mythic_rating"`
		} `json:"best_runs"`
	} `json:"current_period"`
}

func (b *PeriodDungeon) Rating() float32 {
	return float32(b.CurrentMythicRating.Rating)
}
