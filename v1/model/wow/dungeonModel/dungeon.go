package dungeonModel

type Dungeon struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type DungeonDetail struct {
	ID               int    `json:"id" gorm:"index"`
	Name             string `json:"name"`
	MapID            int    `json:"map_id"`
	DungeonID        int    `json:"dungeon_id"`
	KeyStoneUpgrade1 int    `json:"keystone_upgrad1"`
	KeyStoneUpgrade2 int    `json:"keystone_upgrad2"`
	KeyStoneUpgrade3 int    `json:"keystone_upgrad3"`
	IsTracked        bool   `json:"is_tracked"`
	ShortCut         string `json:"short_cut"`
}

type CurrentSeasonInfo struct {
	SeasonID int    `json:"season_id"`
	PeriodID int    `json:"period_id"`
	Name     string `json:"name"`
}
