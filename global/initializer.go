package global

import "go.uber.org/fx"

var Providers = []fx.Option{}
var Invokers = []fx.Option{}

func Clear() {
	Providers = nil
	Invokers = nil
}
