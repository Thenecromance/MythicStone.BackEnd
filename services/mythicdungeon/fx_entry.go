package mythicdungeonservice

import (
	"MythicStone/services/player"
)

func FxNew(player *playerservice.Service) *Service {
	s := &Service{
		player: player,
	}

	return s
}
