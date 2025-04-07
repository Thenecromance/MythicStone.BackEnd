package ratedClient

import (
	"MythicStone/v2/Interface"
	"net/http"

	"golang.org/x/time/rate"
)

var mod *Module

type Module struct {
	clientFactory
	limiters []*rate.Limiter
}

// Run implements Interface.IModule.
func (m *Module) Run() error {
	// panic("unimplemented")

	// rated client don't need to be run
	// this is just a placeholder to satisfy the interface
	return nil
}

// Name implements Interface.IModule.
func (m *Module) Name() string {
	return "module.ratedClient"
}

func Do(req *http.Request, limitType int) (*http.Response, error) {
	if mod.limiters[limitType] != nil {
		if err := mod.limiters[limitType].Wait(req.Context()); err != nil {
			return nil, err
		}
	}
	return mod.Client(limitType).Do(req)
}

func NewModule() Interface.IModule {
	return &Module{
		clientFactory: clientFactory{
			clients: make(map[int]*http.Client),
		},
		limiters: make([]*rate.Limiter, 3),
	}
}
