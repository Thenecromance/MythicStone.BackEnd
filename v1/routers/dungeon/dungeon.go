package Impldungeon

import (
	"MythicStone/v1/routers/Response"
	"MythicStone/v1/services/dungeonService"
	"github.com/gin-gonic/gin"
)

type DungeonResponse struct {
	Name     string `json:"name"`
	Id       int    `json:"id"`
	LevelUp  []int  `json:"level_up"`
	ShortCut string `json:"short_cut"`
}

func GetDungeonList(c *gin.Context) {

	list := dungeonService.GetSeasonDungeonList()

	var response []DungeonResponse
	for _, v := range list {
		response = append(response, DungeonResponse{
			Name:     v.Name,
			Id:       v.ID,
			LevelUp:  []int{v.KeyStoneUpgrade1, v.KeyStoneUpgrade2, v.KeyStoneUpgrade3},
			ShortCut: v.ShortCut,
		})
	}

	resp := Response.Response{}
	resp.Data = response
	resp.Message = &Response.Message{
		Level: Response.Success,
		Msg:   "success",
	}

	c.JSON(200, &resp)
}
