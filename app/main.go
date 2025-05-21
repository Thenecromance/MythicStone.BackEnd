package main

import (
	"MythicStone/engine"
	"MythicStone/global"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"go.uber.org/fx"
)

var app *fx.App

func initApp() {
	defer global.Clear()
	options := []fx.Option{
		fx.Provide(
			engine.FxNew,
		),
		fx.Invoke(engine.Invoker),
		fx.NopLogger,
	}
	options = append(options, global.Providers...) // Append global.Providers
	options = append(options, global.Invokers...)  // Append global.Invokers
	app = fx.New(options...)                       // Pass options as variadic arguments
}

func RunServer(cmd *cobra.Command, args []string) {
	initApp()
	if err := app.Err(); err != nil {
		log.Fatal(err)
	}
	app.Run()
}

func main() {

	if err := global.RootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}

type RealmData struct {
	Current float32
	Top     float32
}
type PlayerData map[string]RealmData     // 玩家名 -> 分数数据
type MythicStoneDB map[string]PlayerData // 服务器名 -> 玩家数据
func ConvertToLuaTable(db MythicStoneDB) string {
	var builder strings.Builder
	builder.WriteString("_G.Mythic_Stone_DB= ")
	builder.WriteString("{")
	firstServer := true
	for server, players := range db {
		if !firstServer {
			builder.WriteString(",")
		}
		firstServer = false
		builder.WriteString("\n")
		builder.WriteString(fmt.Sprintf(`["%s"]={`, server))
		//firstPlayer := true
		for player, realmData := range players {
			builder.WriteString("\t\t")
			builder.WriteString(fmt.Sprintf(`["%s"]={%f,%f}`, player, realmData.Current, realmData.Top))
			builder.WriteString(",\n")

		}
		builder.WriteString("}\n")
	}
	builder.WriteString("}")
	return builder.String()
}

func to_luaTable() {
	buf, err := os.ReadFile("data.lua")
	if err != nil {
		panic(err)
	}
	var db MythicStoneDB
	json.Unmarshal(buf, &db)
	luaTable := ConvertToLuaTable(db)
	os.WriteFile("data_1.lua", []byte(luaTable), 0644)
}
