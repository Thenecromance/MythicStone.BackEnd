package corsModule

import (
	"context"
	"github.com/spf13/viper"
)

type Module struct {
	allowOrigin      string
	allowMethods     string
	allowHeaders     string
	exposeHeaders    string
	maxAge           string
	allowCredentials string
}

func (m *Module) onStart(ctx context.Context) error {
	m.allowOrigin = viper.GetString("cors.allow_origin")
	m.allowMethods = viper.GetString("cors.allow_methods")
	m.allowHeaders = viper.GetString("cors.allow_headers")
	m.exposeHeaders = viper.GetString("cors.expose_headers")
	m.maxAge = viper.GetString("cors.max_age")
	m.allowCredentials = viper.GetString("cors.allow_credentials")

	return nil
}

func New() *Module {
	return &Module{}
}
