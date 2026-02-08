package playerservicemodel

const (
	Normal       = iota
	Updating     // means this player is updating their state now
	NeedToUpdate // notice the system that this player needs to update, so the system will update this player later
	NotAllowed   // means this player is not allowed to show, so this player will not be update anymore
	NotInDB      // means this player is not exist in the remote server, so this player will not be update anymore
	NotExists    // means this player is checked not exists, so this player will not be update anymore
)

