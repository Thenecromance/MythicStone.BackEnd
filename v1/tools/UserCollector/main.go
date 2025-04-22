package main

import (
	"MythicStone/v1/global"
	"MythicStone/v1/initialize"
	"MythicStone/v1/utils/Config"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/WarCraftLog"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gorm.io/gorm/clause"
)

/* // main is the entry point of the application. It initializes the configuration and database,
// loads or fetches the server list, updates the server list from files, and processes the servers.
func main() {
	initializeConfigAndDatabase()
	serverList := loadOrFetchServerList()
	updateServerListFromFiles(serverList) // Update server list based on existing files

	processServers(serverList)
	log.Info("Application finished.")
}

// initializeConfigAndDatabase initializes the application configuration and database connection.
// It also ensures the PlayerModel schema is migrated into the database.
func initializeConfigAndDatabase() {
	if err := Config.Initialize(); err != nil {
		log.Error("Failed to initialize configuration:", err)
		panic(err)
	}
	if err := initialize.Initialize(); err != nil {
		log.Error("Failed to initialize database:", err)
		panic(err)
	}
	global.DB.AutoMigrate(&warcraftModel.PlayerModel{})
	log.Info("Configuration and database initialized successfully.")
}

// loadOrFetchServerList loads the server list from a local JSON file if it exists.
// If the file does not exist, it fetches the server list from the WarCraftLog API
// and saves it to the local file.
func loadOrFetchServerList() []WarCraftLog.ServerResult {
	log.Info("Loading or fetching server list...")
	var serverList []WarCraftLog.ServerResult

	if file.Exists("./data/server.json") {
		log.Info("Loading server list from local file...")
		buf, _ := os.ReadFile("./data/server.json")
		json.Unmarshal(buf, &serverList)
		log.Info("Server list loaded from local file.")
	} else {
		log.Info("Fetching server list from API...")
		serverList = WarCraftLog.RequestAllServersPlayerCount()
		buf, _ := json.Marshal(serverList)
		if err := os.WriteFile("./data/server.json", buf, 0644); err != nil {
			log.Error("Failed to write server.json:", err)
		} else {
			log.Info("Server list fetched and saved to local file.")
		}
	}
	saveServerList(serverList)
	return serverList
}

// updateServerListFromFiles reads all files in the "./data" directory and updates the serverList.
// If a file with the format "server_name-serveridx-page.json" exists, it marks the corresponding server as finished.
func updateServerListFromFiles(serverList []WarCraftLog.ServerResult) {
	log.Info("Updating server list from existing files in ./data...")
	files, err := filepath.Glob("./data/*.json")
	if err != nil {
		log.Error("Failed to read files from ./data:", err)
		return
	}

	for _, filePath := range files {
		fileName := filepath.Base(filePath)
		parts := strings.Split(fileName, "-")
		if len(parts) < 3 {
			continue // Skip files that don't match the expected format
		}

		serverName := parts[0]
		id, err := strconv.Atoi(parts[1])
		if err != nil {
			log.Error("Failed to parse server ID from file name:", err)
		}
		ss := strings.Split(parts[2], ".")
		pageIdx, err := strconv.Atoi(ss[0])
		if err != nil {
			log.Error("Failed to parse page index from file name:", err)
		}

		for i := range serverList {
			if serverList[i].Name == serverName && serverList[i].Id == id && serverList[i].PageIndex == pageIdx {
				serverList[i].Finished = true
				log.Infof("Marked server as finished: %s", serverName)
				break
			}
		}
	}
	saveServerList(serverList)
	log.Info("Server list updated from files.")
}

// processServers iterates through the server list in groups of 100 and processes each group sequentially.
// After processing each group, the updated server list is saved.
func processServers(serverList []WarCraftLog.ServerResult) {
	log.Info("Processing servers in groups of 100...")
	var wg sync.WaitGroup
	var quit atomic.Bool
	groupSize := 100

	for start := 0; start < len(serverList); start += groupSize {
		if quit.Load() {
			log.Warn("Quit flag is set. Exiting processing loop.")
			break
		}

		end := start + groupSize
		if end > len(serverList) {
			end = len(serverList)
		}
		group := serverList[start:end]
		log.Infof("Processing group: %d to %d", start, end-1)

		for i := 0; i < len(group); i++ {
			if quit.Load() {
				log.Warn("Quit flag is set. Exiting inner loop.")
				break
			}

			wg.Add(1)
			server := group[i]

			if server.Finished {
				// log.Info("Skipping server (already finished):", server.Name)
				wg.Done()
				continue
			}

			log.Info("Processing server:", server.Name)

			go func(svr *WarCraftLog.ServerResult) {
				defer wg.Done()
				for {
					players, err := WarCraftLog.RequestPlayerByServerPage(svr)
					if err != nil {
						log.Warn("Error occurred while requesting players for server:", svr.Name, "Error:", err)
						log.Info("Rate limit reached, waiting for 1 hour...")
						quit.Store(true)
						break
					}

					svr.Finished = true

					log.Info("Successfully processed server:", svr.Name, "Players fetched:", len(players))
					break
				}
			}(&server)
		}
		wg.Wait()
		saveServerList(serverList)
		log.Infof("Finished processing group: %d to %d", start, end-1)
	}

	log.Info("Finished processing all servers.")
}

var rwlock sync.RWMutex

// saveServerList saves the updated server list to a local JSON file.
func saveServerList(serverList []WarCraftLog.ServerResult) {
	rwlock.Lock()
	defer rwlock.Unlock()
	log.Info("Saving server list to local file...")
	buf, _ := json.Marshal(serverList)
	if err := os.WriteFile("./data/server.json", buf, 0644); err != nil {
		log.Error("Failed to write server.json:", err)
	} else {
		log.Info("Server list saved successfully.")
	}
}
*/

func initializeConfigAndDatabase() {

	if err := Config.Initialize(); err != nil {
		log.Error("Failed to initialize configuration:", err)
		panic(err)
	}
	if err := initialize.ToolInitialize(); err != nil {
		log.Error("Failed to initialize database:", err)
		panic(err)
	}
	global.DB.AutoMigrate(&WarCraftLog.WCLPlayer{})
	log.Info("Configuration and database initialized successfully.")
}

func importFromLocalFiles() {
	datacollection := make([]WarCraftLog.WCLPlayer, 0)

	dir, _ := os.ReadDir("./v2")
	for _, d := range dir {
		fInfo, _ := d.Info()
		//check is json or not
		if strings.HasSuffix(fInfo.Name(), ".json") {
			buf, _ := os.ReadFile("./v2/" + fInfo.Name())

			var datas []WarCraftLog.WCLPlayer
			json.Unmarshal(buf, &datas)
			datacollection = append(datacollection, datas...)
		}
	}

	fmt.Println("len(datacollection):", len(datacollection))
	// save to mysql

	global.DB.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).CreateInBatches(datacollection, 100)
}
func loadraiderio() {
	buf, _ := os.ReadFile("./v2/players.txt")
	players := strings.Split(string(buf), "\n")
	datacollection := make([]WarCraftLog.WCLPlayer, 0)
	for _, player := range players {
		if player == "" {
			continue
		}
		sp := strings.Split(player, "-")

		datacollection = append(datacollection, WarCraftLog.WCLPlayer{
			Name:   sp[0],
			Server: sp[1],
			Level:  80,
		})
	}
	fmt.Println("len(datacollection):", len(datacollection))
	// save to mysql

	global.DB.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).CreateInBatches(datacollection, 100)

}
func main() {
	initializeConfigAndDatabase()
	// importFromLocalFiles()
	loadraiderio()
	return
	cli := WarCraftLog.New()

	cli.LoadServerList()

	for i := 247; i < cli.ServerCount(); i++ { // so fucking ,just temp for get first time initialize
		cli.GetPlayerList(i + 1)
	}

}
