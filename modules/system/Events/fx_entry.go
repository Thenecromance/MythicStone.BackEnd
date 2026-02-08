package Events

import (
	"MythicStone/global"
	"MythicStone/modules/system/logger"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	//global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
}
type Result struct {
	fx.Out
	Module *Module
}

func FxNew(p Params) Result {
	m := &Module{
		logger: logger.GetLoggerByName("events"),
		channel: gochannel.NewGoChannel(
			gochannel.Config{},
			watermill.NewStdLogger(true, true),
		),
	}

	return Result{
		Module: m,
	}
}
