package apiUpdater

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"io"
	"net/http"
	"strings"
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

func updateFromRemote() []ApiGroup {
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
		ApiList []ApiGroup `json:"resources"`
	}

	if err = json.Unmarshal(buf, &Response); err != nil {

		fmt.Printf("failed to unmarshal api list: %v\n", err)
		//fmt.Printf("%s\n", string(buf))
		return nil
	}

	/*for _, group := range Response.ApiList {
		fmt.Printf("API Group: %s\n", group.ApiGroupName)
		for _, api := range group.Apis {
			fmt.Printf("  API: %s\n", api.ApiGroupName)
			fmt.Printf("    URL: %s\n", api.Path)
			fmt.Printf("    Description: %s\n", api.Description)
		}
	}*/

	return Response.ApiList
}

func parseTemplate() {
	t, err := template.New("tmpl").Parse(apiTmpl)
	if err != nil {
		fmt.Printf("Error parsing template: %v\n", err)
		return
	}

	apis := updateFromRemote()
	apiGroup := apis[0]
	apiGroup.fixed()
	//io.Writer
	//write to string
	stringWriter := &strings.Builder{}

	/*for _, apiGroup := range apis {

	}*/

	err = t.Execute(stringWriter, apiGroup)
	if err != nil {
		fmt.Printf("Error executing template: %v\n", err)
		return
	}
	fmt.Println(stringWriter.String())

}
