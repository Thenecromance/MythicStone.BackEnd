package storage

import (
	"MythicStone/global"
	"MythicStone/modules/storage/cache/compressor"
	"MythicStone/modules/system/logger"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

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

	s := New(logger.GetLoggerByName("storage"), p.Compressor)

	return Result{Storage: s}, nil
}

func Invoker(s Storage) {
}
