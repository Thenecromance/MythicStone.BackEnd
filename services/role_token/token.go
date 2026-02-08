package role_token

type TokenContainer struct {
	Token     string `json:"token"`      // Token string
	Allow     bool   `json:"allow"`      // Whether the token is allowed
	UpdatedAt int64  `json:"updated_at"` // Last updated timestamp
}
