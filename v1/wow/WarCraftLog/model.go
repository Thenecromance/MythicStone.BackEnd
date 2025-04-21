package WarCraftLog

type RateLimitData struct {
	LimitPerHour        int     `json:"limitPerHour"`
	PointsSpentThisHour float32 `json:"pointsSpentThisHour"`
	PointsResetIn       int     `json:"pointsResetIn"`
}

type playerResponse struct {
	Data struct {
		WorldData struct {
			Region struct {
				Servers struct {
					Data []struct {
						Characters struct {
							Data []struct {
								Name  string `json:"name"`
								Level int    `json:"level"`
							} `json:"data"`
							LastPage int `json:"last_page"`
						} `json:"characters"`
						Name string `json:"name"`
					} `json:"data"`
				} `json:"servers"`
			} `json:"region"`
		} `json:"worldData"`
	} `json:"data"`
}
type WCLPlayer struct {
	Name   string `json:"name" gorm:"primaryKey"`
	Server string `json:"server" gorm:"primaryKey"`
	Level  int    `json:"level"`
}

type PlayerListWithPage struct {
	Players  []WCLPlayer `json:"players"`
	LastPage int         `json:"last_page"`
}
