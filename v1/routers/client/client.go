package ImplClient

import (
	"MythicStone/v1/routers/Response"
	"MythicStone/v1/services/clientService"
	"MythicStone/v1/storage/locals"
	"MythicStone/v1/utils/log"
	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {

	var uid string
	var token string
	resp := Response.Response{}

	type LoginRequest struct {
		UID string `form:"uid"`
	}
	var req LoginRequest

	if err := c.ShouldBind(&req); err != nil {

		resp := Response.Response{}

		resp.Message = &Response.Message{
			Level: Response.Error,
			Msg:   "you don't have permission to access this resource",
		}
		log.Error(err)
		c.JSON(200, resp)
		return
	}

	if req.UID == "" {
		//log.Warn(c.Request.RemoteAddr, "'s uid is empty!!")
		resp.AddError("you don't have permission to access this resource")
		c.JSON(200, resp)
		return
	}

	uid = req.UID

	if obj := locals.GetUser(uid); obj == nil {
		resp.AddError("Invalid UID")
		c.JSON(200, resp)
		c.Abort()
		return
	}

	token, err := clientService.SignToken(uid)
	if err != nil {
		return
	}

	c.SetCookie("token", token, 3600, "/", "www.mythicstone.plus", false, true)

	resp.Data = struct {
		UID   string `json:"uid"`
		Token string `json:"token"`
	}{
		UID:   uid,
		Token: token,
	}

	resp.Message = &Response.Message{
		Level: Response.Success,
		Msg:   "login success",
	}

	c.JSON(200, resp)
}

func Register(c *gin.Context) {
	var uid string
	var err error
	var token string
	resp := Response.Response{}
	type RegisterResponse struct {
		UID   string `json:"uid"`
		Token string `json:"token"`
	}
	var rResp RegisterResponse

	uid, err = clientService.RequestNewUID()
	if err != nil {
		resp.AddError("user count has been reached the limit")
		c.JSON(200, resp)
		return
	}

	// sign a new token for the user
	token, err = clientService.SignToken(uid)

	if err != nil {
		resp.AddError("fail to sign token for this user")
		c.JSON(200, resp)
		return
	}

	c.SetCookie("token", token, 3600, "/", "www.mythicstone.plus", false, true)

	rResp.UID = uid
	rResp.Token = token
	resp.AddSuccess(rResp)
	c.JSON(200, resp)
}
