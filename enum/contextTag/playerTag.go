package contextTag

const (
	PlayerName        = "PlayerName"
	PlayerRealm       = "PlayerRealm"
	PlayerSearchError = "PlayerSearchError"
)

const (
	PlayerErrorFailedToSearch = "PlayerFailedToSearch" // player search failed, usually due to network issues
	PlayerErrorNotFound       = "PlayerNotFound"       // player not found in the database
	PlayerErrorNotAllowed     = "PlayerNotAllowed"     // player not allowed to access the service
)
