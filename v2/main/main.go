package main

import (
	"MythicStone/v2/core"
	"MythicStone/v2/global"
	apiControllerModule "MythicStone/v2/modules/apiController"
	blizzardapiModule "MythicStone/v2/modules/apis/blizzardapi"
	cnapiModule "MythicStone/v2/modules/apis/cnapi"
	authModule "MythicStone/v2/modules/auth"
	ratedClientModule "MythicStone/v2/modules/ratedClient"
	scheduleModule "MythicStone/v2/modules/schedule"

	_ "MythicStone/v2/initialize"
)

// load sequence should be :
// 1. core
// 2. modules
// 3. services
// 4. run

func main() {
	engine := core.New()
	global.Engine = engine

	// due to this version's engine does not using dependency injection
	// we need to add modules manually
	// in the future, we will use dependency injection to add modules
	// and remove this part
	engine.Add(
		apiControllerModule.New(),
		authModule.New(),
		ratedClientModule.New(),
		scheduleModule.New(),

		blizzardapiModule.New(),
		cnapiModule.New(),
	)

	// start the engine
	engine.Run()

}
