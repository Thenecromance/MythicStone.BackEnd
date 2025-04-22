package WarCraftLog

import (
	"MythicStone/v1/global"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/WarCraftLog/params"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gorm.io/gorm/clause"
)

/*
 process sequence:
1. get the access token from WarCraftLog server
2. so far we know the CN region is 5, it contain 372 servers , so we can split to 372 large jobs to different goroutines (but we know if app make too much request in different goroutines, it will be blocked by the server)
*/

var (
	apiUrl = "https://www.warcraftlogs.com/api/v2/client"
)

type WCLClient struct {
	auth    *authenticator
	rate    *rate
	cli     *http.Client
	servers []string
	lock    sync.Mutex
}

func New() *WCLClient {
	w := &WCLClient{
		auth:    newAuthenticator(),
		rate:    &rate{},
		cli:     &http.Client{},
		servers: make([]string, 0),
	}

	return w
}

func (w *WCLClient) ServerCount() int {
	w.lock.Lock()
	defer w.lock.Unlock()
	return len(w.servers)
}

func (w *WCLClient) request(req *http.Request) []byte {
	for attempt := range 3 {
		w.rate.waitRate()
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Authorization", "Bearer "+w.auth.safeToken())
		resp, err := w.cli.Do(req)

		if err != nil {
			log.Warn("Error making request:", err)
			return nil
		}

		defer resp.Body.Close()
		if buf, err := io.ReadAll(resp.Body); err != nil {
			log.Info(string(buf))
			log.Warn("Error reading response body:", err)
			return nil
		} else {
			switch resp.StatusCode {
			case 200:
				{
					log.Info("Response success! Code 200")
					var Response struct {
						Data struct {
							RateLimitData `json:"rateLimitData"`
						} `json:"data"`
					}
					json.Unmarshal(buf, &Response)
					w.rate.updateRateLimitData(Response.Data.RateLimitData)

					return buf
				}
			case 429: // Rate limit reached
				{
					log.Warn("Response code 429: Rate limit reached, waiting for reset")
					w.rate.forceStop()
					time.Sleep(time.Duration(w.rate.pointsResetIn+5) * time.Second) // Add buffer to avoid immediate retry
				}
			case 504:
				{
					log.Info("Response code 504: Gateway timeout, retrying...")
				}
			default:
				log.Infof("fail to request data from WarCraftLog, start retry %d ", attempt)
				time.Sleep(1 * time.Second) // sleep 1 second and retry
			}
		}
	}
	return nil
}

/* func (w *WCLClient) retry(req *http.Request) []byte {
	for attempt := 1; attempt <= 3; attempt++ {
		log.Infof("Retry attempt %d...", attempt)
		time.Sleep(1 * time.Second) // Add delay between retries
		if buf := w.request(req); buf != nil {
			return buf
		}
	}
	log.Errorf("Failed to request after 3 retries")
	buf, _ := io.ReadAll(req.Body)
	log.Infof("Payload is %s", string(buf))

	return nil
} */

func (w *WCLClient) execute(payload io.Reader, postProcesshandler func([]byte) any) (result any, succeed bool) {
	req, _ := http.NewRequest("POST", apiUrl, payload)

	buf := w.request(req)

	if buf == nil {
		return nil, false
	}

	return postProcesshandler(buf), true
}

func (w *WCLClient) parseServerList(buf []byte) any {

	log.Debug(string(buf))
	var response struct {
		Data struct {
			WorldData struct {
				Region struct {
					Servers struct {
						Data []struct {
							Name string `json:"name"`
						} `json:"data"`
					} `json:"servers"`
				} `json:"region"`
			} `json:"worldData"`
		} `json:"data"`
	}

	json.Unmarshal(buf, &response)

	{
		for _, server := range response.Data.WorldData.Region.Servers.Data {
			w.servers = append(w.servers, server.Name)
		}
		log.Infof("Get %d servers from CN region", len(response.Data.WorldData.Region.Servers.Data))
	}
	return nil
}

func (w *WCLClient) GetCNServerList() {
	w.lock.Lock()
	defer w.lock.Unlock()

	form := url.Values{}
	query := `query ServerList($page:Int) {
		rateLimitData {
			limitPerHour
			pointsSpentThisHour
			pointsResetIn
		}
		worldData {
			region(id: 5) {
				servers(page: $page, limit: 100) {
					data {
						name
					}
				}
			}
		}
	}`

	form.Add("query", query)
	args := params.ServerListArgs{}

	for idx := 1; idx <= 4; idx++ {
		args.Page = idx
		form.Add("variables", args.ToJson())
		payload := strings.NewReader(form.Encode())

		if _, sucess := w.execute(payload, w.parseServerList); !sucess {
			log.Info("Error getting server list")
		}
	}

	log.Info("Get server list from CN region")
	log.Infof("Total %d servers", len(w.servers))

}

func (w *WCLClient) LoadServerList() {
	w.lock.Lock()
	defer w.lock.Unlock()

	const filePath = "./v2/server.txt"
	if buf, err := os.ReadFile(filePath); err != nil {
		log.Error("Failed to read server.json:", err)
	} else {
		lines := strings.Split(string(buf), "\n")
		for _, line := range lines {
			if line != "" {
				w.servers = append(w.servers, line)
			}
		}
		log.Infof("Server list loaded from local file. server count: %d", len(w.servers))
		return
	}

	w.GetCNServerList()
	//todo: just temp to place this shit at here
	os.WriteFile(filePath, []byte(strings.Join(w.servers, "\n")), 0644)
}

//----------------------------------------------------------------------
// Player Collector
//----------------------------------------------------------------------

func (w *WCLClient) parsePlayers(buf []byte) any {
	var resp playerResponse
	json.Unmarshal(buf, &resp)

	ret := &PlayerListWithPage{}
	ret.Players = make([]WCLPlayer, 0)

	if len(resp.Data.WorldData.Region.Servers.Data) == 0 {
		log.Error("response data is 0 ")
		return ret
	}
	ret.LastPage = resp.Data.WorldData.Region.Servers.Data[0].Characters.LastPage

	svrName := resp.Data.WorldData.Region.Servers.Data[0].Name
	players := resp.Data.WorldData.Region.Servers.Data[0].Characters.Data

	if len(players) == 0 {
		log.Error("response data player is 0 in ", svrName)
		return ret
	}

	for _, player := range players {
		if player.Level == 80 {
			data := WCLPlayer{
				Name:   player.Name,
				Level:  player.Level,
				Server: svrName,
			}
			ret.Players = append(ret.Players, data)
		}
	}

	return ret
}

var count atomic.Int32

func (w *WCLClient) storePlayers(players []WCLPlayer) {
	/* 	w.lock.Lock()
	   	defer w.lock.Unlock() */

	if len(players) == 0 {
		return
	}
	go global.DB.Clauses(clause.OnConflict{UpdateAll: true}).Create(&players)

	data, _ := json.Marshal(players)
	cnt := count.Load()
	os.WriteFile(fmt.Sprintf("./v2/%s-%d.json", players[0].Server, cnt), data, 0644)
	count.Store(cnt + 1)
}

func (w *WCLClient) GetPlayerList(svrIdx int) {
	w.lock.Lock()
	defer w.lock.Unlock()

	count.Store(0)
	log.Info("start parsing ", w.servers[svrIdx-1])
	defer log.Info("finished parsing ", w.servers[svrIdx-1])
	var wg sync.WaitGroup

	form := url.Values{}
	query := `query RequestPlayer($serverIdx :Int,$serverPage:Int) {
    rateLimitData {
        limitPerHour
        pointsSpentThisHour
        pointsResetIn
    }
    worldData {
        region(id: 5) {
            servers(limit: 1, page: $serverIdx) {
                data {
                    characters(page: $serverPage, limit: 2000) {
                        data {
                            name
                            level
                        }
                        last_page
                    }
                    name
                }
            }
        }
    }
}`
	form.Add("query", query)
	args := params.PlayerData{
		ServerIdx: svrIdx,
	}
	form.Set("variables", args.ToJson())

	payload := strings.NewReader(form.Encode())

	result, succeed := w.execute(payload, w.parsePlayers)
	if !succeed {
		log.Warn("\tError getting player list")
		return
	}

	data, ok := result.(*PlayerListWithPage)
	if !ok {
		log.Warn("\tError parsing player list")
		return
	}

	w.storePlayers(data.Players)

	page := data.LastPage
	sem := make(chan struct{}, 10) // limit to 20 goroutines
	for idx := 2; idx <= page; idx++ {
		args.ServerPage = idx
		form.Set("variables", args.ToJson())
		payload := strings.NewReader(form.Encode())

		sem <- struct{}{} // acquire a slot
		go func(payload io.Reader) {
			defer func() { <-sem }() // release the slot
			var resp *PlayerListWithPage
			players, success := w.execute(payload, w.parsePlayers)
			if !success {
				log.Warn("\tError parsing player list")
				return
			}

			resp, ok := players.(*PlayerListWithPage)
			if !ok {
				log.Warn("\tError parsing player list")
				return
			}
			w.storePlayers(resp.Players)
		}(payload)
	}
	wg.Wait()
	log.Infof("Get player list from server %s", w.servers[svrIdx-1])
}
