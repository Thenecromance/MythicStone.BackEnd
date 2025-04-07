package ratedClient

import (
	"golang.org/x/time/rate"
	"net/http"
)

var mod *Module

type Module struct {
	clientFactory
	limiters []*rate.Limiter
}

func Do(req *http.Request, limitType int) (*http.Response, error) {
	if mod.limiters[limitType] != nil {
		if err := mod.limiters[limitType].Wait(req.Context()); err != nil {
			return nil, err
		}
	}
	return mod.Client(limitType).Do(req)
}
