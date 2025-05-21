package Events

import (
	"MythicStone/Interface"
	"MythicStone/global"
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
	Logger Interface.LoggerModule
}
type Result struct {
	fx.Out
	Module *Module
}

func FxNew(p Params) Result {
	m := &Module{
		logger: p.Logger.GetLoggerByName("events"),
		channel: gochannel.NewGoChannel(
			gochannel.Config{OutputChannelBuffer: 1000},
			watermill.NewStdLogger(true, true),
		),
	}

	return Result{
		Module: m,
	}
}
