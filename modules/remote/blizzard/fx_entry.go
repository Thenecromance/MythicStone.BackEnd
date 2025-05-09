package blizzardModule

import (
	"MythicStone/global"
	"MythicStone/modules/remote/blizzard/helper"
	scheduleModule "MythicStone/modules/schedule"
	zapModule "MythicStone/modules/system/zap"
	"context"

	"github.com/spf13/viper"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

func FxNew(lc fx.Lifecycle,
	logger *zapModule.Module,
	schedule *scheduleModule.Module,
) *Module {
	m := &Module{
		_logger: logger.SugaredLogger().Named("blz"),
		cli:     helper.NewRatedClient(),
	}
	m.region = viper.GetString(tag + ".region")
	m.locale = viper.GetString(tag + ".locale")
	m.auth_url = viper.GetString(tag + ".auth_url")
	m.client_id = viper.GetString(tag + ".client_id")
	m.client_secret = viper.GetString(tag + ".client_secret")
	requestHandler = m.do
	m.authorization()
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			schedule.AddSchedule("0 0 */23 * * ?", m.authorization)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})

	return m
}
