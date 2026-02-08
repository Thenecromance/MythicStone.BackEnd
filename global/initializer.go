package global

import "go.uber.org/fx"

var Providers = make([]fx.Option, 0)
var Invokers = make([]fx.Option, 0)

func Clear() {
	Providers = nil
	Invokers = nil
}
