package main

import (
	"MythicStone/v1/initialize"
	"MythicStone/v1/services/playerService"
	"MythicStone/v1/utils/Config"
)

func main() {

	if err := Config.Initialize(); err != nil {
		panic(err)
		return
	}
	if err := initialize.Initialize(); err != nil {
		panic(err)
		return
	}

	playerService.ReqeustAllPlayer()

	// block until all players are updated

	// Core := core.New()

	// {
	// 	Core.RunAndAddSchedule("0 5 * * 4", dungeonService.UpdateDungeonService) // Every Thursday at 5:00
	// 	Core.RunAndAddSchedule("0 5 * * 4", dungeonService.UpdateSeasonID)       // Every Thursday at 5:00
	// 	// Core.RunAndAddSchedule("30 * * * *", opScoreService.UpdatePlayerOpScore) // Every 30 minutes process
	// }

	// {
	// 	e := Core.GetEngine()
	// 	{
	// 		cli := e.Group("/client")
	// 		routers.RegisterClientService(cli)
	// 	}

	// 	api := e.Group("/api")
	// 	api.Use(clientService.MiddleWare()) // use jwt middleware

	// 	v1 := api.Group("/v1")
	// 	{
	// 		routers.RegisterBlackListService(v1)
	// 		routers.RegisterPlayerService(v1)
	// 		routers.RegisterDungeonService(v1)
	// 	}

	// 	img := e.Group("/img")
	// 	{
	// 		routers.RegisterImageService(img)
	// 		img.Static("/avatar", "./userAvatar")
	// 	}
	// }

	// Core.Run()

}
