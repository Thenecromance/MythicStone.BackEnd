package blacklist

import (
	ContextKey "MythicStone/v1/global/Context"
	"MythicStone/v1/model"
	"MythicStone/v1/model/wow"
	"MythicStone/v1/routers/Response"
	"MythicStone/v1/services/blackListService"
	"MythicStone/v1/services/playerService"
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
)

// user add target player to the blacklist

type BlackListOperationResult struct {
	Success bool
	Message string
}

func AddBlackList(c *gin.Context) {
	var Input struct {
		Name   string `form:"name"`
		Realm  string `form:"realm"`
		Reason string `form:"reason"`
	}
	var resp Response.Response

	if (c.ShouldBind(&Input)) != nil {
		resp.AddError("you don't have permission to access this api")
		c.JSON(200, resp)
		return
	}

	data, ok := c.Get(ContextKey.UserID)
	if !ok {
		resp.AddError("you don't have permission to access this api")
		c.JSON(200, resp)
		return
	}

	_, info := playerService.GetPlayerInfo(context.Background(), Input.Name, Input.Realm)
	if info == nil {
		resp.AddError("Player not found")
		c.JSON(200, resp)
		return
	}

	if data == nil {
		resp.AddError("Invalid user")
		c.JSON(200, resp)
		return
	}
	user := data.(*model.User)

	if blackListService.AddPlayerToBlackList(user.ID, info.BNetID, Input.Name, Input.Realm, Input.Reason) {
		resp.AddMessage(Response.Success, fmt.Sprintf("%s-%s has been added to the blacklist", Input.Name, Input.Realm))
		resp.Data = BlackListOperationResult{
			Success: true,
			Message: fmt.Sprintf("%s-%s has been added to the blacklist", Input.Name, Input.Realm),
		}

	} else {
		resp.AddError("fail to add player to the blacklist")
	}

	c.JSON(200, resp)
}

func GetBlackList(c *gin.Context) {
	var resp Response.Response
	data, ok := c.Get(ContextKey.UserID)
	if !ok {
		resp.AddError("you don't have permission to access this api")
		c.JSON(200, resp)
		return
	}

	if data == nil {
		resp.AddError("Invalid user")
		c.JSON(200, resp)
		return
	}
	user := data.(*model.User)

	list := blackListService.GetBlackList(user.ID)

	var listResponse []wow.SuspendedPlayerResponse

	for _, v := range list {
		listResponse = append(listResponse, wow.SuspendedPlayerResponse{
			UserName: v.UserName,
			Realm:    v.Realm,
			Reason:   v.Reason,
		})
	}

	resp.AddSuccess(listResponse)
	c.JSON(200, resp)
}

func RemoveFromBlackList(c *gin.Context) {
	var resp Response.Response
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	if (c.ShouldBind(&Input)) != nil {
		resp.AddError("you don't have permission to access this api")
		c.JSON(200, resp)
		return
	}

	data, ok := c.Get(ContextKey.UserID)
	if !ok {
		resp.AddError("you don't have permission to access this api")
		c.JSON(200, resp)
		return
	}

	result := blackListService.PlayerIsInBlackList(data.(*model.User).ID, Input.Name, Input.Realm)
	if result == nil {
		resp.AddError("Player not found in the blacklist")
		c.JSON(200, resp)
		return
	}

	if result.ClientID != data.(*model.User).ID {
		resp.AddError("You don't have permission to remove this player from the blacklist")
		c.JSON(200, resp)
		return
	}

	if blackListService.RemovePlayerFromBlackList(data.(*model.User).ID, result.BNetID) {
		resp.AddMessage(Response.Success, "Player has been removed from the blacklist")
		resp.Data = BlackListOperationResult{
			//Name:  Input.Name,
			//Realm: Input.Realm,
			Success: true,
			Message: "Player has been removed from the blacklist",
		}
	} else {
		resp.AddError("Something goes wrong....")
		resp.Data = BlackListOperationResult{
			Success: false,
			Message: "fail to remove player from the blacklist, please Contact the admin",
		}
	}
	c.JSON(200, resp)
	return

}
