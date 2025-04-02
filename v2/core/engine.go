package core

import (
	"MythicStone/v2/core/schedule"

	"github.com/gin-gonic/gin"
)

type Engine struct {
	gin *gin.Engine

	schedule *schedule.Schedule
}

// Run starts the engine
func (e *Engine) Run() {

	e.schedule.Run()

	e.gin.Run()
}

func New() *Engine {

	return &Engine{
		gin:      gin.Default(),
		schedule: schedule.New(),
	}
}
