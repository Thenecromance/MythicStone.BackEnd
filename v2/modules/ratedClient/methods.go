package ratedClientModule

import "net/http"

func (m *Module) Do(req *http.Request, limitType int) (*http.Response, error) {
	if m.limiters[limitType] != nil {
		if err := m.limiters[limitType].Wait(req.Context()); err != nil {
			return nil, err
		}
	}
	return m.factory.Client(limitType).Do(req)
}
