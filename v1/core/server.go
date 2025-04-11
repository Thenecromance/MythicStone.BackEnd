package core

import (
	"MythicStone/v1/utils/log"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"io"
	"os"
)

type Core struct {
	engine   *gin.Engine
	schedule *cron.Cron
}

func (c *Core) RunAndAddSchedule(spec string, cmd func()) error {
	go cmd()
	return c.AddSchedule(spec, cmd)
}
func (c *Core) AddSchedule(spec string, cmd func()) error {
	// run cmd() first

	_, err := c.schedule.AddFunc(spec, cmd)
	return err
}

func (c *Core) Run() {
	c.schedule.Start()
	if err := c.engine.Run(); err != nil {
		log.Error(err)
	}

}

func (c *Core) GetEngine() *gin.Engine {
	return c.engine
}

func New() *Core {
	gin.DisableConsoleColor()
	// 记录到文件。
	f, _ := os.Create("logs/gin.log")
	gin.DefaultWriter = io.MultiWriter(f)

	s := cron.New()
	c := &Core{
		engine:   gin.Default(),
		schedule: s,
	}

	return c
}
