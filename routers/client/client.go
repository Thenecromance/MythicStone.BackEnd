package ImplClient

import (
	"MythicStone/routers/Response"
	"MythicStone/services/clientService"
	"MythicStone/storage/locals"
	"MythicStone/utils/log"
	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {

	header := c.GetHeader("Authorization")
	var uid string
	var token string
	resp := Response.Response{}
	if header == "mythicstone.plus.user" {

		var err error
		uid, err = clientService.FirstTimeLogin() // HL

		if err != nil {
			log.Error(err)
			resp.Message = &Response.Message{
				Level: Response.Error,
				Msg:   "sorry there is no available token for you",
			}
			c.JSON(200, resp)
			return
		}

	} else {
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
			resp := Response.Response{}
			resp.Message = &Response.Message{
				Level: Response.Error,
				Msg:   "you don't have permission to access this resource",
			}
			c.JSON(200, resp)
			return
		}

		uid = req.UID

	}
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

	c.SetCookie("token", token, 3600, "/", "localhost", false, true)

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
