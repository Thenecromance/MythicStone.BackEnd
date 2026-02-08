//go:build dev
// +build dev

package apiUpdater

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"text/template"

	"github.com/bytedance/sonic"
	"github.com/spf13/cobra"
)

var (
	Command = &cobra.Command{
		Use:   "api",
		Short: "auto generate api code",
		Long:  `this tool will be request from the offcial blizzard api summary and generate the api code (in golang) for update the api useage`,
	}

	ApiUpdateCommand = &cobra.Command{
		Use:   "update",
		Short: "auto update all wow api(blizzard side)",
		Run: func(cmd *cobra.Command, args []string) {
			var wg sync.WaitGroup
			wg.Add(5)

			// retail version
			/*go*/
			func() {
				defer wg.Done()
				parseTemplate("wowRetail", "./api/wow/DataService/", "https://develop.battle.net/api/pages/content/documentation/world-of-warcraft/game-data-apis.json")
				parseTemplate("wowRetail", "./api/wow/ProfileService/", "https://develop.battle.net/api/pages/content/documentation/world-of-warcraft/profile-apis.json")
			}()

			// Wow Classic version
			go func() {
				defer wg.Done()
				parseTemplate("wowClassic", "./api/wowClassic/DataService/", "https://develop.battle.net/api/pages/content/documentation/world-of-warcraft-classic/game-data-apis.json")
				parseTemplate("wowClassic", "./api/wowClassic/ProfileService/", "https://develop.battle.net/api/pages/content/documentation/world-of-warcraft-classic/profile-apis.json")
			}()
			// D3 support
			go func() {
				defer wg.Done()
				// CN data not supported
				//parseTemplate("D3", "./api/D3/Community/CN/", "https://develop.battle.net/api/pages/content/documentation/diablo-3/community-apis-cn.json")
				parseTemplate("D3", "./api/D3/Community/", "https://develop.battle.net/api/pages/content/documentation/diablo-3/community-apis.json")

				parseTemplate("D3", "./api/D3/DataService/", "https://develop.battle.net/api/pages/content/documentation/diablo-3/game-data-apis.json")
			}()
			//HeartStone support
			go func() {
				defer wg.Done()

				parseTemplate("HeartStone", "./api/HeartStone/DataService/", "https://develop.battle.net/api/pages/content/documentation/hearthstone/game-data-apis.json")
			}()
			go func() {
				defer wg.Done()
				// CN data not supported
				//parseTemplate("SC", "./api/StarCraftII/Community/CN/", "https://develop.battle.net/api/pages/content/documentation/starcraft-2/community-apis-cn.json")
				parseTemplate("SC", "./api/StarCraftII/Community/", "https://develop.battle.net/api/pages/content/documentation/starcraft-2/community-apis.json")
				parseTemplate("SC", "./api/StarCraftII/DataService/", "https://develop.battle.net/api/pages/content/documentation/starcraft-2/game-data-apis.json")
			}()

			wg.Wait()
		},
	}
)

func init() {
	Command.AddCommand(ApiUpdateCommand)
}

func updateFromRemote(apiPath string) []*ApiGroup {
	url := apiPath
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

	if err = sonic.Unmarshal(buf, &Response); err != nil {

		fmt.Printf("failed to unmarshal api list: %v\n", err)
		//fmt.Printf("%s\n", string(buf))
		return nil
	}

	return Response.ApiList
}

func parseTemplate(pkgName string, folder string, apiPath string) {
	t, err := template.New("tmpl").Parse(apiTmpl)
	if err != nil {
		fmt.Printf("Error parsing template: %v\n", err)
		return
	}

	apis := updateFromRemote(apiPath)

	os.MkdirAll(folder, os.ModePerm)
	for _, apiGroup := range apis {
		apiGroup.fixed()
		file, err := os.Create(folder + apiGroup.ApiGroupName + ".go")
		if err = t.Execute(file, map[string]any{
			"PkgName":      pkgName,
			"ApiGroupName": apiGroup.ApiGroupName,
			"Apis":         apiGroup.Apis,
		}); err != nil {
			fmt.Printf("Error executing template: %v\n", err)
			return
		}
		fmt.Printf("generate api %s\n", apiGroup.ApiGroupName)
	}

	// Generate the index file
	indexFile, err := os.Create(folder + "entry.go")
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
		"PkgName": pkgName,
		"Apis":    apis,
	}); err != nil {
		fmt.Printf("Error executing index template: %v\n", err)
		return
	}
}
