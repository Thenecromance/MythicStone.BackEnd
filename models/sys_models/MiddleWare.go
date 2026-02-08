package sys_models

import "github.com/gin-gonic/gin"

type MiddleWare struct {
	Name        string          `json:"name,omitempty" yaml:"name"`
	Handler     string          `json:"handler,omitempty" yaml:"handler"`
	HandlerFunc gin.HandlerFunc `json:"-" yaml:"-"` // Handler function for the middlewares
}
