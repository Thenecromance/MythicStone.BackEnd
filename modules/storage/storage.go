package storage

import (
	"MythicStone/Interface"
	"MythicStone/modules/storage/cache/compressor"
)

type UnifiedStorage struct {
	logger      Interface.Logger
	cache       Cache
	persistence Persistence
	compressor  compressor.Compressor
	// queue       Queue
}

func New(logger Interface.Logger, compressor compressor.Compressor) Storage {
	return &UnifiedStorage{
		logger:     logger,
		compressor: compressor,
	}
}
