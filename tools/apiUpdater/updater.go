package apiUpdater

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"io"
	"net/http"
	"os"
	"text/template"
)

var (
	Command = &cobra.Command{
		Use:   "api",
		Short: "auto generate api code",
		Long:  `auto generate api code`,
	}

	ApiUpdateCommand = &cobra.Command{
		Use:   "update",
		Short: "auto update all wow api(blizzard side)",
		Run: func(cmd *cobra.Command, args []string) {
			parseTemplate()
		},
	}
)

func init() {
	Command.AddCommand(ApiUpdateCommand)
}

func updateFromRemote() []*ApiGroup {
	url := "https://develop.battle.net/api/pages/content/documentation/world-of-warcraft/game-data-apis.json"
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("failed to get api list: %v", err)
		return nil
	}
	defer resp.Body.Close()
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("failed to read response body: %v", err)
		return nil
	}

	var Response struct {
		ApiList []*ApiGroup `json:"resources"`
	}

	if err = json.Unmarshal(buf, &Response); err != nil {

		fmt.Printf("failed to unmarshal api list: %v\n", err)
		//fmt.Printf("%s\n", string(buf))
		return nil
	}

	return Response.ApiList
}

func parseTemplate() {
	t, err := template.New("tmpl").Parse(apiTmpl)
	if err != nil {
		fmt.Printf("Error parsing template: %v\n", err)
		return
	}

	apis := updateFromRemote()

	os.Mkdir("./api", os.ModePerm)
	for _, apiGroup := range apis {
		apiGroup.fixed()
		file, err := os.Create("./api/" + apiGroup.ApiGroupName + ".go")
		if err = t.Execute(file, apiGroup); err != nil {
			fmt.Printf("Error executing template: %v\n", err)
			return
		}
		fmt.Printf("generate api %s\n", apiGroup.ApiGroupName)
	}

	// Generate the index file
	indexFile, err := os.Create("./api/index.go")
	if err != nil {
		fmt.Printf("Error creating index file: %v\n", err)
		return
	}
	indexTmpl, err := template.New("index").Parse(apiListTmpl)
	if err != nil {
		fmt.Printf("Error parsing index template: %v\n", err)
		return
	}
	if err = indexTmpl.Execute(indexFile, map[string]any{
		"Apis": apis,
	}); err != nil {
		fmt.Printf("Error executing index template: %v\n", err)
		return
	}
}
