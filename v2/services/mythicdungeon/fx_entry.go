package mythicdungeonservice

import playerservice "MythicStone/v2/services/player"

func FxNew(player *playerservice.Service) *Service {
	s := &Service{
		player: player,
	}

	return s
}
