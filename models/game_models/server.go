package game_models

import "time"

type Server struct {
	ID   int    `json:"serverId"`
	Name string `json:"serverName"` // Server name
	Slug string `json:"serverSlug"` // Server slug

	CreatedAt time.Time
	UpdatedAt time.Time
}
