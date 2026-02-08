//go:build fx
// +build fx

package mysqlModule

import (
	"MythicStone/global"
	"MythicStone/modules/database"

	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
}

type Result struct {
	fx.Out
	Db database.Persistence
}

func FxNew(p Params) (Result, error) {
	persi := New()
	return Result{Db: persi}, nil
}
