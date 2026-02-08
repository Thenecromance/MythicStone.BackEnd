package corsModule

import (
	"MythicStone/Interface"
	"MythicStone/modules/system/logger"
	"context"
	"github.com/spf13/viper"
)

const ModuleVersion = "0.1.0"

type Module struct {
	logger Interface.Logger

	allowOrigins     []string
	allowMethods     []string
	allowHeaders     []string
	exposeHeaders    []string
	maxAge           int
	allowCredentials bool
}

func (m *Module) onStart(ctx context.Context) error {
	m.logger.Infof("start cors middle ware... Version:%s", ModuleVersion)

	return nil
}

func New() *Module {
	m := &Module{
		logger: logger.GetLoggerByName("cors"),
	}

	m.allowOrigins = viper.GetStringSlice("cors.allow_origin")
	m.allowMethods = viper.GetStringSlice("cors.allow_methods")
	m.allowHeaders = viper.GetStringSlice("cors.allow_headers")
	m.exposeHeaders = viper.GetStringSlice("cors.expose_headers")
	m.maxAge = viper.GetInt("cors.max_age")
	m.allowCredentials = viper.GetBool("cors.allow_credentials")
	return m
}
