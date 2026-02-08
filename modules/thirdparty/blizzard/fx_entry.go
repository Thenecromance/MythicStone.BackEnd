package blizzardModule

import (
	"MythicStone/global"
	scheduleModule "MythicStone/modules/schedule"
	"MythicStone/modules/system/logger"
	"MythicStone/modules/thirdparty/blizzard/helper"
	"context"

	"github.com/spf13/viper"
	"go.uber.org/fx"

	data "MythicStone/modules/thirdparty/blizzard/api/wow/DataService"
	profile "MythicStone/modules/thirdparty/blizzard/api/wow/ProfileService"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew))
	// global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc fx.Lifecycle

	Schedule *scheduleModule.Module
}

type Result struct {
	fx.Out
	Module *Module
}

func FxNew(p Params) (Result, error) {
	m := &Module{
		logger: logger.GetLoggerByName("bllizard api"),
		cli:    helper.NewRatedClient(),
	}
	m.region = viper.GetString(tag + ".region")
	m.locale = viper.GetString(tag + ".locale")
	m.authUrl = viper.GetString(tag + ".auth_url")
	m.clientId = viper.GetString(tag + ".client_id")
	m.clientSecret = viper.GetString(tag + ".client_secret")
	//requestHandler = m.do

	m.Data = data.ApiFactory(m.do)
	m.Profile = profile.ApiFactory(m.do)

	m.authorization()
	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			p.Schedule.AddSchedule("0 0 */23 * * ?", m.authorization)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})

	return Result{Module: m}, nil
}
