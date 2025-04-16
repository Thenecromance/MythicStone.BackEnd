package WarCraftLog

import (
	"MythicStone/v1/global"
	"MythicStone/v1/model/warcraftModel"
	"MythicStone/v1/utils/log"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"gorm.io/gorm/clause"
)

var (
	apiUrl = "https://www.warcraftlogs.com/api/v2/client"
)

type GraphQLRequest struct {
	Query     string      `json:"query"`
	Variables interface{} `json:"variables,omitempty"`
}

type GraphQLResponse struct {
	Data struct {
		WorldData struct {
			Region struct {
				Servers struct {
					Data []struct {
						Name       string `json:"name"`
						Characters struct {
							Data []struct {
								Id            int    `json:"id"`
								CanonicalID   int    `json:"canonicalID"`
								Name          string `json:"name"`
								RecentReports struct {
									Data []struct {
										EndTime int64 `json:"endTime"`
									} `json:"data"`
								} `json:"recentReports"`
							} `json:"data"`
							LastPage int `json:"last_page"`
							Total    int `json:"total"`
						} `json:"characters"`
					} `json:"data"`
					LastPage int `json:"last_page"`
					Total    int `json:"total"`
				} `json:"servers"`
			} `json:"region"`
		} `json:"worldData"`
	} `json:"data"`
}

type ServerResult struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	// Characters int    `json:"characters"`
	PageIndex int `json:"pages"`

	Finished bool `json:"finished"`
}

type ErrorResponse struct {
	Status int    `json:"status"`
	Error  string `json:"error"`
}

func RequestPlayerByServerWithPages(serverIdx, playerPage int) (players []*warcraftModel.PlayerModel, err error) {
	log.Infof("RequestPlayerByServerWithPages %d - %d ", serverIdx, playerPage)
	var variables struct {
		ServerIdx     int `json:"idx"`
		CharacterPage int `json:"page"`
	}
	variables.ServerIdx = serverIdx
	variables.CharacterPage = playerPage

	query := `query GetPlayerName(
		$idx :Int!
		$page:Int!
	) {
		worldData {
			region(id: 5) {
				servers(limit: 1, page: $idx) {
					data {
						characters(limit:2000, page: $page) {
							data {
								name
							}
						}
					}
				}
			}
		}
	}`
	vars, _ := json.Marshal(variables)
	form := url.Values{}
	form.Add("query", query)
	form.Add("variables", string(vars))

	reqBody := strings.NewReader(form.Encode())

	req, _ := http.NewRequest("POST", apiUrl, reqBody)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	buf, _ := request(req)

	resp := ErrorResponse{}
	json.Unmarshal(buf, &resp)
	if resp.Status != 0 {
		log.Info("reached the limit of request")
		log.Info("dump the latest reqeust", variables)
		return nil, fmt.Errorf("reached the limit of request")
	}

	var response GraphQLResponse
	err = json.Unmarshal(buf, &response)
	if err != nil {
		log.Info(string(buf))
		return
	}

	players = make([]*warcraftModel.PlayerModel, 0)
	for _, server := range response.Data.WorldData.Region.Servers.Data {
		for _, character := range server.Characters.Data {
			player := &warcraftModel.PlayerModel{
				Name: character.Name,
			}
			players = append(players, player)
		}
	}
	return
}

// RequestPlayerByServerPage requests player data for a given server using multiple threads.
// If any thread encounters an error, the entire request is considered failed, and an error is returned.
func RequestPlayerByServerPage(server *ServerResult) (players []*warcraftModel.PlayerModel, err error) {

	var lock sync.Mutex
	// var wg sync.WaitGroup
	var requestFailed bool

	players = make([]*warcraftModel.PlayerModel, 0)

	pagePlayers, pageErr := RequestPlayerByServerWithPages(server.Id, server.PageIndex)
	if pageErr != nil {
		log.Error("Error requesting page:", server.PageIndex, "for server:", server.Name, "Error:", pageErr)
		lock.Lock()
		requestFailed = true
		lock.Unlock()
		return
	}

	if pagePlayers == nil {
		log.Warnf("No players found for server %s on page %d", server.Name, server.PageIndex)
		return
	}

	for j := 0; j < len(pagePlayers); j++ {
		pagePlayers[j].Realm = server.Name
	}

	lock.Lock()
	defer lock.Unlock()

	global.DB.Clauses(
		clause.OnConflict{UpdateAll: true}).CreateInBatches(pagePlayers, 100)
	buf, _ := json.Marshal(pagePlayers)
	os.WriteFile(fmt.Sprintf("./data/%s-%d-%d.json", server.Name, server.Id, server.PageIndex), buf, 0644)

	players = append(players, pagePlayers...)

	if requestFailed {
		return nil, fmt.Errorf("failed to request data for server: %s", server.Name)
	}

	return players, nil
}

var id = 1

func requestAllServersPlayerCount(ServerPage int) []ServerResult {
	query := `query GetPlayerName(
	$server_limit: Int!
	$server_page: Int!
) {
	worldData {
		region(id: 5) {
			servers(limit: $server_limit, page: $server_page) {
				data {
					name
					characters(limit: 1, page: 1) {
						total
					}
				}
				last_page
				total
			}
			}
	}
}
`
	var variables struct {
		Server     int `json:"server_limit"`
		ServerPage int `json:"server_page"`
	}
	variables.Server = 100
	variables.ServerPage = ServerPage

	vars, _ := json.Marshal(variables)

	form := url.Values{}
	form.Add("query", query)
	form.Add("variables", string(vars))

	reqBody := strings.NewReader(form.Encode())

	req, _ := http.NewRequest("POST", apiUrl, reqBody)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	buf, _ := request(req)

	var Response struct {
		Data struct {
			WorldData struct {
				Region struct {
					Servers struct {
						Data []struct {
							Name       string `json:"name"`
							Characters struct {
								Total int `json:"total"`
							} `json:"characters"`
						} `json:"data"`
						LastPage int `json:"last_page"`
						Total    int `json:"total"`
					} `json:"servers"`
				} `json:"region"`
			} `json:"worldData"`
		} `json:"data"`
	}

	json.Unmarshal(buf, &Response)

	servers := make([]ServerResult, 0)

	for _, server := range Response.Data.WorldData.Region.Servers.Data {
		for pageidx := 0; pageidx < (server.Characters.Total/2000)+1; pageidx++ {
			result := ServerResult{
				Id:        id,
				Name:      server.Name,
				PageIndex: pageidx + 1,
			}
			servers = append(servers, result)
		}

		id++
	}

	return servers
}

// RequestAllServersPlayerCount requests all servers and their player count
func RequestAllServersPlayerCount() []ServerResult {
	result := make([]ServerResult, 0)
	for i := 1; i <= 4; i++ { //total 372  players , so it should be 4 pages
		servers := requestAllServersPlayerCount(i)
		result = append(result, servers...)
	}
	return result
}
