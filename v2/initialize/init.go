package initialize

import "MythicStone/v2/Interface"

var (
	ModuleList  []Interface.IModule
	ServiceList []Interface.IService
)

func init() {
	initConfig()

	initList()
}

func initList() {

	ModuleList = make([]Interface.IModule, 0)
	ServiceList = make([]Interface.IService, 0)
}
