package storage

import (
	"MythicStone/modules/storage/cache/compressor"

	"go.uber.org/fx"
)

type Params struct {
	fx.In
	Lc         fx.Lifecycle
	Compressor compressor.Compressor `optional:"true"`
}

type Result struct {
	fx.Out
	Storage Storage
}

func FxNew(p Params) (Result, error) {

	s := New(nil, p.Compressor)

	return Result{Storage: s}, nil
}
