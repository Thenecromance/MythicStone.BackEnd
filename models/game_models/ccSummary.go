package game_models

type IDSummary struct {
	Code int `json:"code"`
	Data struct {
		Uid           int            `json:"uid"`
		IsSelfRole    bool           `json:"isSelfRole"`
		IsLeiHuoAuth  bool           `json:"isLeiHuoAuth"`
		BaseInfo      *CCBaseSummary `json:"baseInfo"`
		CanShowDetail bool           `json:"canShowDetail"`
	} `json:"data"`
	Success bool   `json:"success"`
	TraceId string `json:"traceId"`
}

type CCBaseSummary struct {
	RoleId             string `json:"roleId"`
	RoleName           string `json:"roleName"`
	RoleLevel          int    `json:"roleLevel"`
	BnetId             int    `json:"bnetId"`
	ServerSlug         string `json:"serverSlug"`
	Gender             string `json:"gender"`
	RaceName           string `json:"raceName"`
	RaceId             int    `json:"raceId"`
	ActiveSpecName     string `json:"activeSpecName"`
	ActiveSpecId       int    `json:"activeSpecId"`
	CharacterClassName string `json:"characterClassName"`
	CharacterClassId   int    `json:"characterClassId"`
	GuildName          string `json:"guildName"`
	FactionName        string `json:"factionName"`
	Faction            string `json:"faction"`
	RealmName          string `json:"realmName"`
}
