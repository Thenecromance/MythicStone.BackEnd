package ratedClientModule

const (
	UnLimited = iota
	NetEase   // request from NetEase to prevent being blocked
	Blizzard  // request from Blizzard due to api token limit
	WarCraftLog
	Count
)
