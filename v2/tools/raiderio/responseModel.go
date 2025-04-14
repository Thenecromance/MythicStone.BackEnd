package raiderio

import (
	"fmt"
	"time"
)

type Response struct {
	Rankings struct {
		RankedGroups []struct {
			Score float64 `json:"score"`
			Run   struct {
				KeystoneTeamId int    `json:"keystone_team_id"`
				Season         string `json:"season"`
				Status         string `json:"status"`
				Dungeon        struct {
					Type                   string `json:"type"`
					Id                     int    `json:"id"`
					Name                   string `json:"name"`
					ShortName              string `json:"short_name"`
					Slug                   string `json:"slug"`
					ExpansionId            int    `json:"expansion_id"`
					IconUrl                string `json:"icon_url"`
					Patch                  string `json:"patch"`
					WowInstanceId          int    `json:"wowInstanceId"`
					MapChallengeModeId     int    `json:"map_challenge_mode_id"`
					KeystoneTimerMs        int    `json:"keystone_timer_ms"`
					NumBosses              int    `json:"num_bosses"`
					GroupFinderActivityIds []int  `json:"group_finder_activity_ids"`
				} `json:"dungeon"`
				KeystoneRunId   int           `json:"keystone_run_id"`
				MythicLevel     int           `json:"mythic_level"`
				ClearTimeMs     int           `json:"clear_time_ms"`
				KeystoneTimeMs  int           `json:"keystone_time_ms"`
				CompletedAt     time.Time     `json:"completed_at"`
				NumChests       int           `json:"num_chests"`
				TimeRemainingMs int           `json:"time_remaining_ms"`
				LoggedRunId     int           `json:"logged_run_id"`
				Videos          []interface{} `json:"videos"`
				WeeklyModifiers []struct {
					Id          int    `json:"id"`
					Icon        string `json:"icon"`
					Name        string `json:"name"`
					Slug        string `json:"slug"`
					Description string `json:"description"`
				} `json:"weekly_modifiers"`
				NumModifiersActive int         `json:"num_modifiers_active"`
				Faction            string      `json:"faction"`
				DeletedAt          interface{} `json:"deleted_at"`
				KeystonePlatoonId  interface{} `json:"keystone_platoon_id"`
				Platoon            interface{} `json:"platoon"`
				Roster             []struct {
					Character struct {
						Name  string `json:"name"`
						Realm struct {
							Id                  int         `json:"id"`
							ConnectedRealmId    int         `json:"connectedRealmId"`
							WowRealmId          interface{} `json:"wowRealmId"`
							WowConnectedRealmId int         `json:"wowConnectedRealmId"`
							Name                string      `json:"name"`
							AltName             string      `json:"altName"`
							Slug                string      `json:"slug"`
							AltSlug             string      `json:"altSlug"`
							Locale              string      `json:"locale"`
							IsConnected         bool        `json:"isConnected"`
							RealmType           string      `json:"realmType"`
						} `json:"realm"`
					} `json:"character"`
				} `json:"roster"`
			} `json:"run"`
		} `json:"rankedGroups"`
		Ui struct {
			LastPage int `json:"lastPage"`
		} `json:"ui"`
	} `json:"rankings"`
}

const member_format = "%s-%s"

// GetPlayers returns the members of the group
func (r *Response) GetPlayers() []string {
	players := make([]string, 0)
	for _, group := range r.Rankings.RankedGroups {
		for _, member := range group.Run.Roster {
			players = append(players, fmt.Sprintf(member_format, member.Character.Name, member.Character.Realm.AltName))
		}
	}
	return players

}
