package Implimgs

import (
	"MythicStone/v1/routers/Response"
	imageservice "MythicStone/v1/services/imageService"
	"MythicStone/v1/utils/log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func tryToLoadFromLocal(name, realm string) []byte {
	str := "./userAvatar/" + name + "-" + realm + ".png"
	log.Info(str)
	// check the file last modified time by using the os.Stat
	fileInfo, err := os.Stat(str)
	if err != nil {
		log.Infof("Stat file not exists")
		return nil
	}

	// if file last mod time is larger than 4 hour ago, then delete the file
	if time.Since(fileInfo.ModTime()).Hours() > 4 {
		log.Infof("file last modified time is larger than 4 hour ago, delete the file")
		return nil
	}

	buf, err := os.ReadFile(str)
	if err != nil {
		return nil
	}
	return buf
}

func ReqeustImage(c *gin.Context) {
	var Input struct {
		Name  string `form:"name"`
		Realm string `form:"realm"`
	}

	resp := Response.Response{}
	if (c.ShouldBind(&Input)) != nil {

		resp.Message = &Response.Message{
			Level: Response.Error,
			Msg:   "invalid input",
		}
		c.JSON(404, resp)
		return
	}

	if buf := tryToLoadFromLocal(Input.Name, Input.Realm); buf == nil {
		log.Infof("load image from local failed, try to create new image")
		path := imageservice.CreatePlayerImage(Input.Name, Input.Realm, 330, 1700)
		buf, err := os.ReadFile(path)
		if err != nil {
			c.JSON(404, resp)
			c.Abort()
			return
		}
		c.Data(200, "image/png", buf)
	} else {

		c.Data(200, "image/png", buf)
	}

}
