package blacklist

import (
	"MythicStone/model"
	"MythicStone/model/wow"
	"MythicStone/routers/Response"
	"MythicStone/services/blackListService"
	"MythicStone/services/playerService"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
)

// user add target player to the blacklist

func AddBlackList(c *gin.Context) {
	var Input struct {
		Name       string `form:"name"`
		Realm      string `form:"realm"`
		Reason     string `form:"reason"`
		ExpireTime int64  `form:"expire_time"`
	}
	var resp Response.Response

	if (c.ShouldBind(&Input)) != nil {
		resp.AddError("you don't have permission to access this api")
		c.JSON(200, resp)
		return
	}

	data, ok := c.Get("userID")
	if !ok {
		resp.AddError("you don't have permission to access this api")
		c.JSON(200, resp)
		return
	}

	info := playerService.GetPlayerInfo(context.Background(), Input.Name, Input.Realm)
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

	if user.RoleLevel != 9 {
		//if expire time larger than 30 days, set it to 30 days
		if Input.ExpireTime > 2592000000 {
			Input.ExpireTime = 2592000000
		}
	}

	if blackListService.AddPlayerToBlackList(user.ID, info.BNetID, Input.Name, Input.Realm, Input.Reason, Input.ExpireTime) {

		resp.AddMessage(Response.Success, fmt.Sprintf("%s-%s has been added to the blacklist", Input.Name, Input.Realm))
		c.JSON(200, resp)
	} else {
		resp.AddError("Something goes wrong....")
		c.JSON(400, resp)
	}
}

func GetBlackList(c *gin.Context) {
	var resp Response.Response

	data, ok := c.Get("userID")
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

	data, ok := c.Get("userID")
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

	blackListService.RemovePlayerFromBlackList(data.(*model.User).ID, result.BNetID)

	resp.AddMessage(Response.Success, "Player has been removed from the blacklist")
	c.JSON(200, resp)
	return

}
