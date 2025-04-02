package main

import (
	"MythicStone/global"
	"MythicStone/initialize"
	"MythicStone/model/warcraftModel"
	"MythicStone/utils/Config"
	"MythicStone/utils/file"
	"MythicStone/utils/log"
	"MythicStone/wow/WarCraftLog"
	"encoding/json"
	"os"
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

	global.DB.AutoMigrate(&warcraftModel.PlayerModel{})
	var serverList []WarCraftLog.ServerResult

	if file.Exists("./data/server.json") {
		buf, _ := os.ReadFile("./data/server.json")
		json.Unmarshal(buf, &serverList)
	} else {
		serverList = WarCraftLog.RequestAllServersPlayerCount()
		buf, _ := json.Marshal(serverList)
		if err := os.WriteFile("./data/server.json", buf, 0644); err != nil {
			log.Error("failed to write server.json")
		}

	}

	for i := 0; i < len(serverList); i++ {
		server := serverList[i]

		if server.Finished {
			continue
		}

		log.Info("server", server.Name)
		players, err := WarCraftLog.RequestPlayerByServer(&server)
		if err != nil {
			log.Info(err)
			break
		}

		{

			serverList[i].Finished = true
			buf, _ := json.Marshal(serverList)
			if err := os.WriteFile("./data/server.json", buf, 0644); err != nil {
				log.Error("failed to write server.json")
			}
		}

		log.Info("players", len(players))
	}
}
