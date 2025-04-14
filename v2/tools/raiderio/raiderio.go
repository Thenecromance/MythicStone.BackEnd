package raiderio

import (
	"MythicStone/v2/global"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/time/rate"
)

func init() {
	global.RootCmd.AddCommand(RaiderioCommand)
	setupCommands()
	client = &http.Client{}
	playerlist = NewConcurrentSet[string]()

}

const uri_fmt = "https://raider.io/api/mythic-plus/rankings/runs?region=cn&season=%s&dungeon=all&strict=false&page=%d&limit=50&minMythicLevel=0&maxMythicLevel=0&eventId=0&faction=&realm=&period=0&recent=false"

var RaiderioCommand = &cobra.Command{
	Use:   "raiderio",
	Short: "Raiderio data collection",
	Long:  "Raiderio data collection",
	Run: func(cmd *cobra.Command, args []string) {

		RequestData(0)
		for i := 1; i <= maxPage; i++ {
			RequestData(i)
		}

		WriteToFile()
	},
}

// command parameters
var nolimit bool
var minLevel int
var season string
var fileName string

// for internal use
var client *http.Client
var playerlist *ConcurrentSet[string]
var maxPage = -1

// rated client
var limiter = rate.NewLimiter(rate.Every(1*time.Second), 1) // 5 request per second

func setupCommands() {
	RaiderioCommand.PersistentFlags().BoolVarP(&nolimit, "nolimit", "n", false, "make request without limit **DANAGER, USE THIS WITH CAUTION, YOU MIGHT BE GOT BANNED BY RAIDER.IO**")
	RaiderioCommand.PersistentFlags().IntVarP(&minLevel, "minlevel", "m", -1, "minimum level of the dungeon's data you want to collect")
	RaiderioCommand.PersistentFlags().StringVarP(&season, "season", "s", "season-tww-2", "the season you want to collect data from")
	RaiderioCommand.PersistentFlags().StringVarP(&fileName, "out", "o", "", "the output file name")
	// RaiderioCommand.PersistentFlags().StringVarP(&mod.Description, "description", "d", "add your module description here", "")
}

func RequestData(page int) {
	uri := fmt.Sprintf(uri_fmt, season, page)
	log.Println("requesting", uri)
	req, err := http.NewRequest("GET", uri, nil)
	if err != nil {
		log.Println("create request error", err)
		return
	}
	if !nolimit {
		limiter.Wait(context.Background())
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Println("request error", err)
		return
	}

	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		log.Println("request error", resp.StatusCode)
		return
	}
	log.Println("response status", resp.StatusCode)
	// read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("read response error", err)
		return
	}

	var response Response
	// process the response body
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Println("unmarshal response error", err)
		return
	}

	for _, players := range response.GetPlayers() {
		log.Println("get player", players)
		playerlist.Add(players)
	}

	// update the maxPage
	if maxPage == -1 {
		maxPage = response.Rankings.Ui.LastPage
	}

}

func WriteToFile() {
	if fileName == "" {
		fmt.Println(playerlist.GetAll())
		return
	}

	file, err := os.Create(fileName)
	if err != nil {
		fmt.Println("create file error", err)
		return
	}
	defer file.Close()

	for _, player := range playerlist.GetAll() {
		file.WriteString(player + "\n")
	}
	fmt.Println("write to file success")
	fmt.Println("total players:", len(playerlist.GetAll()))

}

/* func main() {

	if err := RaiderioCommand.Execute(); err != nil {
		panic(err)
	}

	// block the main thread
	// wait for the user to press enter

	for {
	}
}
*/
