package enum

const (
	StateReady        = iota // already in the cache, can be used directly
	StateUpdating            // means this player is updating their state now
	StateNeedToUpdate        // notice the system that this player needs to update, so the system will update this player later
	StateNotAllowed          // means this player is not allowed to show, so this player will not be update anymore
	StateNotInDB             // means this player is not exist in the remote server, so this player will not be update anymore
	StateNotExists           // means this player is checked not exists, so this player will not be update anymore

)
