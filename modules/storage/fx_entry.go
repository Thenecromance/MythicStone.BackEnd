package storage

import (
	"MythicStone/global"
	"fmt"

	"MythicStone/modules/cache/compressor"
	"MythicStone/modules/database"
	factory "MythicStone/modules/factories"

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
	Db         database.Persistence  `optional:"true"`
	Compressor compressor.Compressor `optional:"true"`
	Caches     *factory.CacheFactory
}

type Result struct {
	fx.Out
	Storage Storage
}

func FxNew(p Params) (Result, error) {

	s := New(
		logger.GetLoggerByName("storage"),
		p.Compressor,
		p.Caches.GetAll(),
		p.Db)

	return Result{Storage: s}, nil
}

func Invoker(s Storage) {

	fmt.Println("storage init")
}
