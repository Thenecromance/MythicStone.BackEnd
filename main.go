package main

import (
	"MythicStone/core"
	"MythicStone/initialize"
	"MythicStone/routers"
	"MythicStone/services/clientService"
	"MythicStone/services/dungeonService"
	"MythicStone/services/opScoreService"
	"MythicStone/utils/Config"
)

func init() {

}

func main() {
	if err := Config.Initialize(); err != nil {
		panic(err)
		return
	}
	if err := initialize.Initialize(); err != nil {
		panic(err)
		return
	}

	Core := core.New()

	{
		Core.RunAndAddSchedule("0 5 * * 4", dungeonService.UpdateDungeonService) // Every Thursday at 5:00
		Core.RunAndAddSchedule("0 5 * * 4", dungeonService.UpdateSeasonID)       // Every Thursday at 5:00
		Core.RunAndAddSchedule("30 * * * *", opScoreService.UpdatePlayerOpScore) // Every 30 minutes process
	}

	{
		e := Core.GetEngine()
		{
			cli := e.Group("/client")
			routers.RegisterClientService(cli)
		}

		api := e.Group("/api")
		api.Use(clientService.MiddleWare()) // use jwt middleware

		v1 := api.Group("/v1")
		{
			routers.RegisterBlackListService(v1)
			routers.RegisterPlayerService(v1)
			routers.RegisterDungeonService(v1)
		}
	}

	Core.Run()

}
