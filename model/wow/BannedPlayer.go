package wow

import "MythicStone/model"

const (
	Pending  = iota // when a playerService is reported, the status is pending
	Banned          // when the system think the playerService should be banned, then this status is set
	Rejected        // when the system don't think the playerService should not be banned, then this status is set

)
const (
	BNet = iota
	Role
)

// these data can be response to the user

type SuspendedPlayerResponse struct {
	UserName string `json:"user_name"` // just let the system to handle this field
	Realm    string `json:"realm"`     // just let the system to handle this field

	Reason string `json:"reason"` // why you want to add this player to the black list
}
type SuspendedPlayer struct {
	BNetID   int `json:"id" gorm:"primary_key"`        // target player which you want to add to the black list
	ClientID int `json:"client_id" gorm:"primary_key"` // who submit this report to the system // default 0 means system
	SuspendedPlayerResponse

	model.Timer
}
