package blacklistservice

import zapModule "MythicStone/v2/modules/zap"

func FxNew(log *zapModule.Module) *Service {
	s := &Service{
		logger: log.SugaredLogger(),
	}

	return s
}
