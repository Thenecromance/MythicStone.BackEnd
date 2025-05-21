package main

import (
	"MythicStone/engine"
	"MythicStone/global"
	"bytes"
	"fmt"
	"log"

	"github.com/gocolly/colly/v2"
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

func colly_test() {
	// Instantiate default collector
	c := colly.NewCollector(colly.AllowURLRevisit())
	//rp, err := proxy.RoundRobinProxySwitcher()
	//
	//if err != nil {
	//	log.Fatal(err)
	//}

	//c.SetProxyFunc(rp)
	c.SetProxy("socks5://192.168.1.1:7890")
	// Print the response
	c.OnResponse(func(r *colly.Response) {
		log.Printf("Proxy Address: %s\n", r.Request.ProxyURL)
		log.Printf("%s\n", bytes.Replace(r.Body, []byte("\n"), nil, -1))
	})

	c.OnRequest(func(r *colly.Request) {
		log.Printf("Visiting %s\n", r.URL)
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Printf("Request URL: %s\n", r.Request.Host)
		log.Printf("Error: %v\n", err)
	})

	// Fetch httpbin.org/ip five times

}
