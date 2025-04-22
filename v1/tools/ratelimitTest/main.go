package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
)

const (
	target = "https://webapi.blizzard.cn/wow-armory-server/api/index?realm_slug=blanchard&role_name=%s"
)

type Player struct {
	Name   string `json:"name"`
	Server string `json:"server"`
}

func main() {
	fmt.Println("test")
	cli := &http.Client{}

	buf, _ := os.ReadFile("../UserCollector/v2/布兰卡德-1.json")

	var playerList []Player
	json.Unmarshal(buf, &playerList)

	var wg sync.WaitGroup
	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func(int) {
			defer wg.Done()
			req, err := http.NewRequest(http.MethodGet, fmt.Sprintf(target, playerList[i].Name), nil)
			if err != nil {
				fmt.Println(err)
			}
			/*		req.AddCookie(&http.Cookie{
					Name:  "blizzard_user_info",
					Value: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6MjAzODEzNjM4LCJiYXR0bGVfdGFnIjoiVGhlbmVjcm9tYW5jIzUxNzA2IiwiZW1haWwiOm51bGwsInBob25lIjpudWxsLCJjYXJkIjpudWxsfQ.hSArNHGDC73VArc5nVFOA58rFmDhUBuG5QpKk4yP_tM",
				})*/

			resp, err := cli.Do(req)
			if err != nil {
				fmt.Println(err)
				return
			}
			defer resp.Body.Close()
			buffer, _ := io.ReadAll(resp.Body)

			os.WriteFile(fmt.Sprintf("%s-%d.json", playerList[i].Name, i), buffer, 0666)

		}(i)
	}

	wg.Wait()
}
