package plugin

import (
	"MythicStone/models/game_models"
	"MythicStone/models/model"
	"MythicStone/modules/system/logger"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"os"
	"text/template"
)

var (
	Command = &cobra.Command{
		Use:   "plugin",
		Short: "auto generate plugin db",
		Long:  `this tool will be request from the offcial blizzard api summary and generate the api code (in golang) for update the api useage`,
		Run: func(cmd *cobra.Command, args []string) {
			viper.SetConfigName("config")
			viper.SetConfigType("yaml")
			viper.AddConfigPath(".")
			viper.ReadInConfig()

			host := viper.GetString("db.mysql.host")
			port := viper.GetInt("db.mysql.port")
			user := viper.GetString("db.mysql.user")
			password := viper.GetString("db.mysql.password")
			dbname := viper.GetString("db.mysql.dbname")
			dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, dbname)
			logger.GetLoggerByName("sql").Debugf("MySQL DSN: %s", dsn)
			var err error
			dia := mysql.New(mysql.Config{
				DSN: dsn, // data source name
			})
			cfg := &gorm.Config{
				CreateBatchSize: 1000,
			}
			client, err := gorm.Open(dia, cfg)
			if err != nil {
				logger.GetLogger().Error(err)
				return
			}

			client.AutoMigrate(&model.Character{})
			client.AutoMigrate(&game_models.Server{})

			serverConvert := make([]*game_models.Server, 0)
			client.Find(&serverConvert)

			fromSlugToName := func(slug string) string {
				for _, server := range serverConvert {
					if server.Slug == slug {
						return server.Name
					}
				}
				return slug
			}

			db := Server{
				Tables: make(map[string][]*Table),
			}
			players := make([]*model.Character, 0)

			client.Where("allow = 1 and level = 80 ").Order("rating desc").Find(&players)

			type CharacterShort struct {
				Class  int
				Rating float32
			}
			bNetToTopCharacter := make(map[int]CharacterShort)
			for _, player := range players {
				if _, ok := bNetToTopCharacter[player.BNetId]; ok {
					if bNetToTopCharacter[player.BNetId].Rating < player.Rating {
						bNetToTopCharacter[player.BNetId] = CharacterShort{
							Class:  player.Class,  // erase the last digit
							Rating: player.Rating, // erase the last digit
						}
					}
				} else {
					bNetToTopCharacter[player.BNetId] = CharacterShort{
						Class:  player.Class,  // erase the last digit
						Rating: player.Rating, // erase the last digit
					}
				}
			}

			for _, player := range players {
				table := &Table{
					Name:    player.Name,
					Current: player.Class,       // erase the last digit
					Top:     int(player.Rating), // erase the last digit
				}
				/*table.Top = int(bNetToTopCharacter[player.BNetId])*/
				sc := bNetToTopCharacter[player.BNetId]
				table.Current = sc.Class   // erase the last digit
				table.Top = int(sc.Rating) // erase the last digit

				serverName := fromSlugToName(player.Realm)
				if _, ok := db.Tables[serverName]; !ok {
					db.Tables[serverName] = make([]*Table, 0)
				}
				db.Tables[serverName] = append(db.Tables[serverName], table)
			}

			parseTemplate(&db)
		},
	}
)

func parseTemplate(server *Server) {
	t, err := template.New("tmpl").Parse(dbTmpl)
	if err != nil {
		fmt.Printf("Error parsing template: %v\n", err)
		return
	}
	os.MkdirAll("./lua", os.ModePerm)
	file, err := os.Create("lua/" + "db.lua")
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer file.Close()

	err = t.Execute(file, server)
	if err != nil {
		fmt.Printf("Error executing template: %v\n", err)
		return
	}
}
