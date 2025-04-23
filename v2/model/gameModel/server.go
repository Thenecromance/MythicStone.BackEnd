package gameModel

type Server struct {
	ID   int    `json:"serverId"`
	Name string `json:"serverName"` // Server name
	Slug string `json:"serverSlug"` // Server slug
}
