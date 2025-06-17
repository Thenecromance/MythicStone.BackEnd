package corsModule

import (
	"context"
	"github.com/spf13/viper"
)

type Module struct {
	allowOrigins     []string
	allowMethods     []string
	allowHeaders     []string
	exposeHeaders    []string
	maxAge           string
	allowCredentials bool
}

func (m *Module) onStart(ctx context.Context) error {
	m.allowOrigins = viper.GetStringSlice("cors.allow_origin")
	m.allowMethods = viper.GetStringSlice("cors.allow_methods")
	m.allowHeaders = viper.GetStringSlice("cors.allow_headers")
	m.exposeHeaders = viper.GetStringSlice("cors.expose_headers")
	m.maxAge = viper.GetString("cors.max_age")
	m.allowCredentials = viper.GetBool("cors.allow_credentials")

	return nil
}

func New() *Module {
	return &Module{}
}
